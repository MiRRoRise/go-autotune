package controller

import "github.com/MiRRoRise/go-autotune/internal/metrics"

type Controller interface {
    Decide(snap metrics.Snapshot) int
}