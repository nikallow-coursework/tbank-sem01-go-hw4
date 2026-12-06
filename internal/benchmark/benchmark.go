// Package benchmark measures rendering modes and prepares their results for reporting.
package benchmark

import (
	"fmt"
	"image"
	"moodcover/internal/render"
	"runtime"
	"time"
)

// Measurement holds one mode's timings in run order.
type Measurement struct {
	Threads   int
	Durations []time.Duration
	// PNGPath is the base name of the PNG beside the report.
	PNGPath string
}

// Measure times repeats calls to Render with the same configuration.
// On success it returns the last image and all durations.
func Measure(cfg render.Config, repeats int) (*image.RGBA, []time.Duration, error) {
	if repeats <= 0 {
		return nil, nil, fmt.Errorf("repeats must be positive, got %d", repeats)
	}

	var last *image.RGBA
	durations := make([]time.Duration, 0)
	for i := range repeats {
		start := time.Now()
		img, err := render.Render(cfg)
		elapsed := time.Since(start)

		if err != nil {
			return nil, nil, fmt.Errorf("repeat %d: %w", i+1, err)
		}
		if elapsed <= 0 {
			return nil, nil, fmt.Errorf("repeat %d: non-positive duration %v", i+1, elapsed)
		}

		durations = append(durations, elapsed)
		if i == repeats-1 {
			last = img
		}
	}

	return last, durations, nil
}

// Environment describes the Go runtime running the benchmark.
type Environment struct {
	OS         string
	Arch       string
	GoVersion  string
	NumCPU     int
	GOMAXPROCS int
}

// CurrentEnvironment captures runtime settings without changing them.
func CurrentEnvironment() Environment {
	return Environment{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		GoVersion:  runtime.Version(),
		NumCPU:     runtime.NumCPU(),
		GOMAXPROCS: runtime.GOMAXPROCS(0),
	}
}
