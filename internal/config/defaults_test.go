package config

import (
	"slices"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	path := writeJSONConfig(t, `{"preset":"energy"}`)
	chill, err := Load(path, Overrides{Preset: new("chill")})
	if err != nil {
		t.Fatalf("Load() switching to chill: %v", err)
	}
	warm, err := paletteByName("warm")
	if err != nil {
		t.Fatalf("paletteByName(warm): %v", err)
	}

	got, err := Load("", Overrides{})
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}

	r := got.Render
	if r.Width != 1920 || r.Height != 1080 || r.Iterations != 5_000_000 {
		t.Errorf("size and iterations = %dx%d, %d, want 1920x1080, 5000000", r.Width, r.Height, r.Iterations)
	}
	if r.Threads != 1 || r.Seed != 5 || r.Symmetry != 1 || r.Gamma != 2.2 ||
		r.ViewportHalfExtent != 1.25 || r.BufferBudgetBytes != 1<<30 || got.Output != "result.png" {
		t.Errorf("default settings = threads=%d seed=%d symmetry=%d gamma=%g viewport=%g budget=%d output=%q",
			r.Threads, r.Seed, r.Symmetry, r.Gamma, r.ViewportHalfExtent, r.BufferBudgetBytes, got.Output)
	}
	if !slices.Equal(r.Transformations, chill.Render.Transformations) {
		t.Errorf("transformations = %+v, want chill %+v", r.Transformations, chill.Render.Transformations)
	}
	if !slices.Equal(r.Palette, warm) {
		t.Errorf("palette = %v, want warm %v", r.Palette, warm)
	}
}
