package benchmark

import (
	"math"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"testing"
	"time"
)

func TestSummarize(t *testing.T) {
	cfg := render.Config{Threads: 8, Iterations: 3}
	measurements := []Measurement{
		{Threads: 8, Durations: []time.Duration{100 * time.Microsecond, 150 * time.Microsecond}},
		{Threads: 1, Durations: []time.Duration{300 * time.Microsecond, 700 * time.Microsecond}},
		{Threads: 2, Durations: []time.Duration{800 * time.Microsecond, 1200 * time.Microsecond}},
	}

	report, err := Summarize(cfg, Environment{}, 2, measurements)

	if err != nil || report.Config.Threads != 1 || report.Repeats != 2 || len(report.Results) != 3 {
		t.Fatalf("Summarize() = (%+v, %v), want three results and baseline config", report, err)
	}

	want := []struct {
		threads, active    int
		mean, speedup, eff float64
	}{
		{8, 3, 0.125, 4, 4.0 / 3},
		{1, 1, 0.5, 1, 1},
		{2, 2, 1, 0.5, 0.25},
	}
	for i, result := range report.Results {
		w := want[i]
		if result.Measurement.Threads != w.threads || result.ActiveWorkers != w.active {
			t.Errorf("result[%d]: threads = %d, active = %d, want %d and %d",
				i, result.Measurement.Threads, result.ActiveWorkers, w.threads, w.active)
		}
		for _, metric := range []struct {
			name      string
			got, want float64
		}{
			{"mean", result.MeanMS, w.mean},
			{"speedup", result.Speedup, w.speedup},
			{"efficiency", result.Efficiency, w.eff},
		} {
			if !(math.Abs(metric.got-metric.want) <= 1e-12) {
				t.Errorf("result[%d] %s = %g, want %g", i, metric.name, metric.got, metric.want)
			}
		}
	}
}

func TestSummarizeLargeDurationsAndSnapshot(t *testing.T) {
	cfg := render.Config{
		Iterations:      1,
		Transformations: []render.TransformationSpec{{Name: "linear", Weight: 1}},
		Palette:         []flame.RGB{{R: 1}},
	}
	const duration = 6_000_000_000_000_000_000 * time.Nanosecond
	measurements := []Measurement{{Threads: 1, Durations: []time.Duration{duration, duration}, PNGPath: "original.png"}}
	env := Environment{OS: "test-os", NumCPU: 2}

	report, err := Summarize(cfg, env, 2, measurements)
	if err != nil {
		t.Fatalf("Summarize(): %v", err)
	}

	cfg.Transformations[0].Weight = 2
	cfg.Palette[0].R = 0
	measurements[0].Durations[0] = 1
	measurements[0].PNGPath = "changed.png"

	baseline := report.Results[0]
	if baseline.MeanMS != 6_000_000_000_000 {
		t.Errorf("MeanMS = %g, want 6e12", baseline.MeanMS)
	}
	if baseline.Measurement.Durations[0] != duration || baseline.Measurement.PNGPath != "original.png" ||
		report.Config.Transformations[0].Weight != 1 || report.Config.Palette[0].R != 1 || report.Environment != env {
		t.Errorf("report is missing original data: %+v", report)
	}
}

func TestSummarizeRejectsInvalidInput(t *testing.T) {
	baseline := Measurement{Threads: 1, Durations: []time.Duration{time.Nanosecond}}
	tests := []struct {
		name         string
		iterations   int64
		repeats      int
		measurements []Measurement
	}{
		{"iterations", 0, 1, []Measurement{baseline}},
		{"repeats", 1, 0, []Measurement{baseline}},
		{"empty measurements", 1, 1, nil},
		{"invalid workers", 1, 1, []Measurement{baseline, {Threads: 0, Durations: baseline.Durations}}},
		{"duplicate baseline", 1, 1, []Measurement{baseline, baseline}},
		{"missing baseline", 1, 1, []Measurement{{Threads: 2, Durations: baseline.Durations}}},
		{"duration count", 1, 2, []Measurement{baseline}},
		{"invalid duration", 1, 1, []Measurement{{Threads: 1, Durations: []time.Duration{0}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Summarize(render.Config{Iterations: tt.iterations}, Environment{}, tt.repeats, tt.measurements)

			if err == nil {
				t.Error("Summarize() succeeded with invalid input")
			}
		})
	}
}
