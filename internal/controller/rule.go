package controller

import (
    "time"
    "github.com/MiRRoRise/go-autotune/internal/metrics"
)

type RuleController struct {
    minWorkers int
    maxWorkers int
    upperThreshold time.Duration
    lowerThreshold time.Duration
    current int
}

func NewRuleController(min, max int, upper, lower time.Duration) *RuleController {
    return &RuleController{
        minWorkers: min, maxWorkers: max,
        upperThreshold: upper, lowerThreshold: lower,
        current: min,
    }
}

func (r *RuleController) Decide(snap metrics.Snapshot) int {
	latency := time.Duration(snap.AvgLatencyMs) * time.Millisecond

	if snap.QueueLen > 100 && r.current < r.maxWorkers {
		r.current = min(r.current+5, r.maxWorkers)
		return r.current
	}

	if latency > r.upperThreshold && r.current < r.maxWorkers {
		r.current = min(r.current+2, r.maxWorkers)
		return r.current
	}

	if latency < r.lowerThreshold &&
		snap.QueueLen == 0 &&
		r.current > r.minWorkers {

		r.current = max(r.current-1, r.minWorkers)
		return r.current
	}

	return r.current
}

func min(a, b int) int { if a < b { return a }; return b }
func max(a, b int) int { if a > b { return a }; return b }