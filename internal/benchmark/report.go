package benchmark

import (
	"errors"
	"fmt"
	"moodcover/internal/render"
	"slices"
	"time"
)

// Result adds statistics to one worker mode. Efficiency is a ratio.
type Result struct {
	Measurement   Measurement
	ActiveWorkers int
	MeanMS        float64
	Speedup       float64
	Efficiency    float64
}

// Report is a snapshot of an experiment. Its caller owns all nested slices
// and must treat them as read-only while a writer uses the report.
type Report struct {
	Config      render.Config
	Environment Environment
	Repeats     int
	Results     []Result
}

// Summarize validates the inputs needed for statistics and copies their slices.
// Results follow the input order, and Config represents the one-worker baseline.
func Summarize(cfg render.Config, environment Environment, repeats int, measurements []Measurement) (Report, error) {
	if cfg.Iterations <= 0 {
		return Report{}, errors.New("iterations must be positive")
	}
	if repeats <= 0 {
		return Report{}, fmt.Errorf("repeats must be positive, got %d", repeats)
	}
	if len(measurements) == 0 {
		return Report{}, errors.New("measurements are empty")
	}

	results := make([]Result, 0, len(measurements))
	seen := make(map[int]bool, len(measurements))
	var baselineMS float64
	for _, measurement := range measurements {
		threads := measurement.Threads
		if threads <= 0 {
			return Report{}, fmt.Errorf("worker count must be positive, got %d", threads)
		}
		if seen[threads] {
			return Report{}, fmt.Errorf("duplicate measurement for %d workers", threads)
		}
		if len(measurement.Durations) != repeats {
			return Report{}, fmt.Errorf("%d workers: got %d durations, want %d", threads, len(measurement.Durations), repeats)
		}

		// Even MaxInt durations at MaxInt64 nanoseconds each fit in float64.
		var sumNS float64
		for i, duration := range measurement.Durations {
			if duration <= 0 {
				return Report{}, fmt.Errorf("%d workers, repeat %d: non-positive duration %v", threads, i+1, duration)
			}
			sumNS += float64(duration)
		}

		meanMS := sumNS / float64(repeats) / float64(time.Millisecond)
		if threads == 1 {
			baselineMS = meanMS
		}

		seen[threads] = true
		measurement.Durations = slices.Clone(measurement.Durations)
		results = append(results, Result{
			Measurement:   measurement,
			ActiveWorkers: int(min(cfg.Iterations, int64(threads))),
			MeanMS:        meanMS,
		})
	}
	if !seen[1] {
		return Report{}, errors.New("missing baseline measurement for 1 worker")
	}

	for i := range results {
		result := &results[i]
		result.Speedup = baselineMS / result.MeanMS
		result.Efficiency = result.Speedup / float64(result.ActiveWorkers)
	}

	cfg.Threads = 1
	cfg.Transformations = slices.Clone(cfg.Transformations)
	cfg.Palette = slices.Clone(cfg.Palette)

	return Report{Config: cfg, Environment: environment, Repeats: repeats, Results: results}, nil
}
