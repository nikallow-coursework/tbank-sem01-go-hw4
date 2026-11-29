package config

import (
	"image"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"reflect"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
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

	got, err := Load("", Overrides{})
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestRenderDefaults(t *testing.T) {
	cfg, err := Load("", Overrides{Width: new(48), Height: new(27)})
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}

	img, err := render.Render(cfg.Render)

	if err != nil || img == nil {
		t.Fatalf("render.Render() = (%v, %v), want an image and no error", img, err)
	}
	if got, want := img.Bounds(), image.Rect(0, 0, 48, 27); got != want {
		t.Errorf("image bounds = %v, want %v", got, want)
	}
}
