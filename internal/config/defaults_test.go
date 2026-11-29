package config

import (
	"image"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"reflect"
	"testing"
)

func TestDefaults(t *testing.T) {
	want := Config{
		Render: render.Config{
			Width:              1920,
			Height:             1080,
			Threads:            1,
			Symmetry:           1,
			Iterations:         2500,
			Seed:               5,
			BufferBudgetBytes:  1 << 30,
			Gamma:              2.2,
			ViewportHalfExtent: 1.25,
			Transformations: []render.TransformationSpec{
				{Name: "linear", Weight: 1, Affine: flame.Affine{A: 0.5, C: -0.9, E: 0.5, F: -0.5}},
				{Name: "linear", Weight: 1, Affine: flame.Affine{A: 0.5, C: 0.9, E: 0.5, F: -0.5}},
				{Name: "sinusoidal", Weight: 1, Affine: flame.Affine{A: 0.5, E: 0.5, F: 0.8}},
			},
			Palette: []flame.RGB{
				{R: 0.20, G: 0.05, B: 0.45},
				{R: 0.90, G: 0.22, B: 0.42},
				{R: 1.00, G: 0.68, B: 0.22},
				{R: 1.00, G: 0.93, B: 0.75},
			},
		},
		Output: "result.png",
	}

	got, err := finalize(defaults())
	if err != nil {
		t.Fatalf("finalize(defaults()): %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("finalize(defaults()) = %+v, want %+v", got, want)
	}
}

func TestDefaultsOwnTheirData(t *testing.T) {
	first, second := defaults(), defaults()

	if first.Width == second.Width || first.Height == second.Height ||
		first.Threads == second.Threads || first.Symmetry == second.Symmetry ||
		first.Iterations == second.Iterations || first.Seed == second.Seed ||
		first.BufferBudgetBytes == second.BufferBudgetBytes || first.Gamma == second.Gamma ||
		first.ViewportHalfExtent == second.ViewportHalfExtent || first.Output == second.Output {
		t.Error("separate defaults() calls share scalar pointers")
	}
	if &first.Functions[0] == &second.Functions[0] {
		t.Error("separate defaults() calls share the functions slice")
	}
	if &first.AffineParams[0] == &second.AffineParams[0] {
		t.Error("separate defaults() calls share the outer affine slice")
	}
	for i, row := range first.AffineParams {
		if &row[0] == &second.AffineParams[i][0] {
			t.Errorf("separate defaults() calls share affine row %d", i)
		}
	}
}

func TestRenderDefaults(t *testing.T) {
	cfg, err := finalize(defaults())
	if err != nil {
		t.Fatalf("finalize(defaults()): %v", err)
	}
	wantBounds := image.Rect(0, 0, cfg.Render.Width, cfg.Render.Height)

	img, err := render.Render(cfg.Render)

	if err != nil || img == nil {
		t.Fatalf("render.Render() = (%v, %v), want an image and no error", img, err)
	}
	if got := img.Bounds(); got != wantBounds {
		t.Errorf("image bounds = %v, want %v", got, wantBounds)
	}
}
