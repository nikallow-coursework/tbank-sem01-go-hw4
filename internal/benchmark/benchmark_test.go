package benchmark

import (
	"image"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"strings"
	"testing"
)

func TestMeasure(t *testing.T) {
	cfg := render.Config{
		Width: 4, Height: 3, Threads: 2, Symmetry: 1, Iterations: 8,
		Seed: 42, BufferBudgetBytes: 1024, Gamma: 1, ViewportHalfExtent: 1,
		Transformations: []render.TransformationSpec{{Name: "linear", Weight: 1, Affine: flame.Affine{A: 1, E: 1}}},
		Palette:         []flame.RGB{{R: 1}, {B: 1}},
	}

	img, durations, err := Measure(cfg, 3)

	if err != nil || img == nil || img.Bounds().Size() != image.Pt(4, 3) {
		t.Fatalf("Measure() image = %v, error = %v, want a 4x3 image", img, err)
	}
	if len(durations) != 3 {
		t.Fatalf("Measure() durations = %v, want 3 measurements", durations)
	}
	for i, duration := range durations {
		if duration <= 0 {
			t.Errorf("repeat %d: duration = %s, want positive", i+1, duration)
		}
	}
}

func TestMeasureErrors(t *testing.T) {
	for _, tt := range []struct {
		repeats int
		want    string
	}{
		{0, "repeats must be positive"},
		{2, "repeat 1: render dimensions must be positive"},
	} {
		img, durations, err := Measure(render.Config{}, tt.repeats)

		if img != nil || durations != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("Measure(repeats=%d) = (%v, %v, %v), want no result and error containing %q",
				tt.repeats, img, durations, err, tt.want)
		}
	}
}
