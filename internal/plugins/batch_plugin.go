package plugins

import (
    "fmt"
    "math/rand"
    "time"

    "github.com/MiRRoRise/go-autotune/internal/metrics"
    "github.com/MiRRoRise/go-autotune/internal/pool"
)

type BatchPlugin struct {
    pool      *pool.WorkerPool
    collector *metrics.Collector
}

func NewBatchPlugin(p *pool.WorkerPool, coll *metrics.Collector) *BatchPlugin {
    return &BatchPlugin{pool: p, collector: coll}
}

func (b *BatchPlugin) Name() string  { return "batch" }
func (b *BatchPlugin) Start() error  { return nil }
func (b *BatchPlugin) Stop() error   { return nil }

func (b *BatchPlugin) RunBatch(n int) string {
    dropped := 0
    for i := 0; i < n; i++ {
        start := time.Now()
        ok := b.pool.Submit(func() {
            sleepMs := rand.Intn(50) + 10
            time.Sleep(time.Duration(sleepMs) * time.Millisecond)
            b.collector.Record(time.Since(start))
        })
        if !ok {
            dropped++
        }
    }
    return fmt.Sprintf("batch %d tasks submitted, %d dropped", n-dropped, dropped)
}