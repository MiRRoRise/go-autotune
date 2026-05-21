package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/MiRRoRise/go-autotune/internal/config"
	"github.com/MiRRoRise/go-autotune/internal/controller"
	"github.com/MiRRoRise/go-autotune/internal/metrics"
	"github.com/MiRRoRise/go-autotune/internal/plugins"
	"github.com/MiRRoRise/go-autotune/internal/pool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var (
	metricLatency = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "autotune_avg_latency_ms",
		Help: "Average request latency in ms",
	})
	metricWorkers = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "autotune_workers",
		Help: "Current number of workers",
	})
	metricQueue = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "autotune_queue_len",
		Help: "Current queue length",
	})
)

func init() {
	prometheus.MustRegister(metricLatency, metricWorkers, metricQueue)
}

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	p := pool.NewWorkerPool(cfg.Pool.QueueSize)
	p.Start(cfg.Pool.InitialWorkers)

	coll := metrics.NewCollector(1000)
	coll.SetWorkersFunc(p.Workers)
	coll.SetQueueLenFunc(p.QueueLen)

	var ctrl controller.Controller
	if cfg.Controller.Type == "rule" {
		ctrl = controller.NewRuleController(
			cfg.Pool.MinWorkers, cfg.Pool.MaxWorkers,
			time.Duration(cfg.Controller.Rule.UpperThresholdMs)*time.Millisecond,
			time.Duration(cfg.Controller.Rule.LowerThresholdMs)*time.Millisecond,
		)
	} else {
		ctrl = controller.NewPIDController(
			cfg.Pool.MinWorkers, cfg.Pool.MaxWorkers,
			time.Duration(cfg.Controller.PID.TargetLatencyMs)*time.Millisecond,
			cfg.Controller.PID.Kp, cfg.Controller.PID.Ki, cfg.Controller.PID.Kd,
		)
	}

	var currentCtrl controller.Controller = ctrl
	var ctrlMu sync.Mutex
	var requestsProcessed atomic.Int64

	go func() {
		ticker := time.NewTicker(time.Duration(cfg.Tuner.IntervalMs) * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			snap := coll.Snapshot()

			metricLatency.Set(snap.AvgLatencyMs)
			metricWorkers.Set(float64(snap.Workers))
			metricQueue.Set(float64(snap.QueueLen))

			ctrlMu.Lock()
			targetWorkers := currentCtrl.Decide(snap)
			ctrlMu.Unlock()

			current := p.Workers()
			if targetWorkers != current {
				log.Printf("[ADAPT] workers: %d → %d | avg: %.1fms | p99: %.1fms | queue: %d",
					current, targetWorkers, snap.AvgLatencyMs, snap.P99LatencyMs, snap.QueueLen)
			} else if rand.Intn(5) == 0 {
				log.Printf("[INFO]  workers: %d | avg: %.1fms | p99: %.1fms | queue: %d",
					current, snap.AvgLatencyMs, snap.P99LatencyMs, snap.QueueLen)
			}

			p.SetWorkers(targetWorkers)
		}
	}()

	queuePlugin := plugins.NewQueuePlugin(p, coll)
	batchPlugin := plugins.NewBatchPlugin(p, coll)

	mux := http.NewServeMux()

	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		done := make(chan struct{})

		submitted := p.Submit(func() {
			sleepMs := rand.Intn(40) + 10
			time.Sleep(time.Duration(sleepMs) * time.Millisecond)
			requestsProcessed.Add(1)
			close(done)
		})

		if !submitted {
			http.Error(w, "queue full", http.StatusTooManyRequests)
			return
		}

		<-done
		coll.Record(time.Since(start))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/controller", func(w http.ResponseWriter, r *http.Request) {
		ctrlMu.Lock()
		defer ctrlMu.Unlock()

		switch r.URL.Query().Get("type") {
		case "pid":
			currentCtrl = controller.NewPIDController(2, 50, 80*time.Millisecond, 0.8, 0.05, 0.3)
			w.Write([]byte("switched to PID"))
		case "rule":
			currentCtrl = controller.NewRuleController(2, 50, 100*time.Millisecond, 40*time.Millisecond)
			w.Write([]byte("switched to Rule"))
		default:
			http.Error(w, "unknown controller type", http.StatusBadRequest)
		}
	})

	mux.HandleFunc("/queue/start", func(w http.ResponseWriter, r *http.Request) {
		rate := 10
		if s := r.URL.Query().Get("rate"); s != "" {
			fmt.Sscanf(s, "%d", &rate)
		}
		queuePlugin.StartWithRate(rate)
		fmt.Fprintf(w, "queue started with rate %d/sec", rate)
	})

	mux.HandleFunc("/batch", func(w http.ResponseWriter, r *http.Request) {
		jobs := 100
		if s := r.URL.Query().Get("jobs"); s != "" {
			fmt.Sscanf(s, "%d", &jobs)
		}
		w.Write([]byte(batchPlugin.RunBatch(jobs)))
	})

	mux.HandleFunc("/plugins", func(w http.ResponseWriter, r *http.Request) {
		for _, p := range []plugins.Plugin{queuePlugin, batchPlugin} {
			fmt.Fprintf(w, "%s\n", p.Name())
		}
	})

	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(coll.Snapshot())
	})

	mux.Handle("/metrics/prometheus", promhttp.Handler())

	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int64{
			"requests_processed": requestsProcessed.Load(),
		})
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("ws upgrade:", err)
			return
		}
		defer conn.Close()

		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for range ticker.C {
			if err := conn.WriteJSON(coll.Snapshot()); err != nil {
				return
			}
		}
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		html, err := os.ReadFile("web/dashboard.html")
		if err != nil {
			http.Error(w, "dashboard not found", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(html)
	})

	srv := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: mux,
	}

	go func() {
		log.Println("Сервис запущен на :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Завершение работы...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	srv.Shutdown(ctx)
	p.Stop()
	log.Println("Сервис остановлен")
}