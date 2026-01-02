package utils

import (
	"time"
)

type BenchmarkResult struct {
	Name     string
	Duration time.Duration
}

func Measure(name string, fn func()) BenchmarkResult {
	start := time.Now()
	fn()
	return BenchmarkResult{
		Name:     name,
		Duration: time.Since(start),
	}
}

func (r BenchmarkResult) Milliseconds() float64 {
	return float64(r.Duration.Microseconds()) / 1000.0
}
