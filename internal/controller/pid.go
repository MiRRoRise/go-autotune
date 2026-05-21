package controller

import (
    "math"
    "time"
    "github.com/MiRRoRise/go-autotune/internal/metrics"
)

type PIDController struct {
    minWorkers int
    maxWorkers int
    target     time.Duration
    Kp, Ki, Kd float64
    prevError  float64
    integral   float64
    lastOutput int
    lastChange time.Time
    cooldown   time.Duration
}

func NewPIDController(min, max int, target time.Duration, Kp, Ki, Kd float64) *PIDController {
    return &PIDController{
        minWorkers: min, maxWorkers: max, target: target,
        Kp: Kp, Ki: Ki, Kd: Kd,
        lastOutput: min, cooldown: 500 * time.Millisecond,
    }
}

func (p *PIDController) Decide(snap metrics.Snapshot) int {
	if time.Since(p.lastChange) < p.cooldown {
		return p.lastOutput
	}
	if snap.QueueLen > 500 {
		return min(p.lastOutput+5, p.maxWorkers)
	}
	if snap.AvgLatencyMs == 0 {
		return p.lastOutput
	}

	err := snap.AvgLatencyMs - float64(p.target.Milliseconds())

	p.integral += err
	if p.integral > 500 {
		p.integral = 500
	}
	if p.integral < -500 {
		p.integral = -500
	}

	derivative := err - p.prevError
	p.prevError = err

	output := p.Kp*err + p.Ki*p.integral + p.Kd*derivative
	delta := int(math.Round(output / 100))
	newWorkers := p.lastOutput + delta

	if newWorkers < p.minWorkers {
		newWorkers = p.minWorkers
	}
	if newWorkers > p.maxWorkers {
		newWorkers = p.maxWorkers
	}

	if newWorkers != p.lastOutput {
		p.lastChange = time.Now()
	}
	p.lastOutput = newWorkers
	return newWorkers
}