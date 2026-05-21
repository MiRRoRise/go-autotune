package plugins

import (
    "context"
    "log"
    "math/rand"
    "time"

    "github.com/MiRRoRise/go-autotune/internal/metrics"
    "github.com/MiRRoRise/go-autotune/internal/pool"
)

type QueuePlugin struct {
    pool      *pool.WorkerPool
    collector *metrics.Collector
    ctx       context.Context
    cancel    context.CancelFunc
}

func NewQueuePlugin(p *pool.WorkerPool, coll *metrics.Collector) *QueuePlugin {
    ctx, cancel := context.WithCancel(context.Background())
    return &QueuePlugin{pool: p, collector: coll, ctx: ctx, cancel: cancel}
}

func (qp *QueuePlugin) Name() string { return "queue" }

func (qp *QueuePlugin) Start() error {
    qp.StartWithRate(10)
    return nil
}

func (qp *QueuePlugin) Stop() error {
    qp.cancel()
    return nil
}

func (qp *QueuePlugin) StartWithRate(ratePerSec int) {
    go func() {
        interval := time.Second / time.Duration(ratePerSec)
        ticker := time.NewTicker(interval)
        defer ticker.Stop()
        for {
            select {
            case <-ticker.C:
                start := time.Now()
                ok := qp.pool.Submit(func() {
                    sleepMs := rand.Intn(100) + 10
                    time.Sleep(time.Duration(sleepMs) * time.Millisecond)
                    qp.collector.Record(time.Since(start))
                })
                if !ok {
                    log.Println("[QUEUE] task dropped: queue full")
                }
            case <-qp.ctx.Done():
                return
            }
        }
    }()
}