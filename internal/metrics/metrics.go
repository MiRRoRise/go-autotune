package metrics

import (
	"runtime"
	"sort"
	"sync"
	"time"
)

type Snapshot struct {
	Timestamp    time.Time `json:"timestamp"`
	AvgLatencyMs float64   `json:"avg_latency_ms"`
	P99LatencyMs float64   `json:"p99_latency_ms"`
	RequestCount int64     `json:"request_count"`
	Workers      int       `json:"workers"`
	QueueLen     int       `json:"queue_len"`
	Goroutines   int       `json:"goroutines"`
}

type Collector struct {
	mu           sync.RWMutex
	latencies    []time.Duration
	maxSamples   int
	requestCount int64
	getWorkers   func() int
	getQueueLen  func() int
}

func NewCollector(maxSamples int) *Collector {
	return &Collector{maxSamples: maxSamples}
}

func (c *Collector) SetWorkersFunc(fn func() int) {
	c.getWorkers = fn
}

func (c *Collector) SetQueueLenFunc(fn func() int) {
	c.getQueueLen = fn
}

func (c *Collector) Record(latency time.Duration) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	c.latencies = append(c.latencies, latency)
	if len(c.latencies) > c.maxSamples {
		c.latencies = c.latencies[len(c.latencies)-c.maxSamples:]
	}
	c.requestCount++
}

func (c *Collector) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	s := Snapshot{Timestamp: time.Now()}

	if len(c.latencies) == 0 {
		return s
	}

	var total time.Duration
	for _, l := range c.latencies {
		total += l
	}
	
	avgDuration := total / time.Duration(len(c.latencies))
	s.AvgLatencyMs = float64(avgDuration.Microseconds()) / 1000.0

	sorted := make([]time.Duration, len(c.latencies))
	copy(sorted, c.latencies)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})

	idx99 := int(float64(len(sorted)) * 0.99)
	if idx99 >= len(sorted) {
		idx99 = len(sorted) - 1
	}

	p99Duration := sorted[idx99]
	s.P99LatencyMs = float64(p99Duration.Microseconds()) / 1000.0
	s.RequestCount = c.requestCount

	if c.getWorkers != nil {
		s.Workers = c.getWorkers()
	}
	if c.getQueueLen != nil {
		s.QueueLen = c.getQueueLen()
	}

	s.Goroutines = runtime.NumGoroutine()

	return s
}
