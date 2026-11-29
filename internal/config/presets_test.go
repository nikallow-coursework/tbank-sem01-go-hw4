package config

import (
	"moodcover/internal/render"
	"slices"
	"testing"
)

func TestLoadPresetLayers(t *testing.T) {
	const independentFields = `"seed":42,"threads":3,"gamma":1.7,"symmetry":4,"viewport_half_extent":2,
		"output":"json.png","buffer_budget_bytes":67108864`
	energy := writeJSONConfig(t, `{"preset":"energy","width":640,`+independentFields+`}`)
	chill := writeJSONConfig(t, `{"width":800,"palette":"mono",`+independentFields+`}`)

	tests := []struct {
		name        string
		path        string
		cli         Overrides
		wantPreset  string
		wantWidth   int
		wantPalette string
	}{
		{name: "JSON selects energy and overrides width", path: energy, wantPreset: "energy", wantWidth: 640},
		{
			name: "CLI repeats energy", path: energy, cli: Overrides{Preset: new("energy")},
			wantPreset: "energy", wantWidth: 640,
		},
		{
			name: "CLI switches to focus", path: energy, cli: Overrides{Preset: new("focus")},
			wantPreset: "focus", wantWidth: 1920,
		},
		{
			name: "CLI fields override focus", path: energy,
			cli:        Overrides{Preset: new("focus"), Width: new(480), Palette: new("mono")},
			wantPreset: "focus", wantWidth: 480, wantPalette: "mono",
		},
		{
			name: "CLI switches back to chill", path: energy, cli: Overrides{Preset: new("chill")},
			wantPreset: "chill", wantWidth: 1920,
		},
		{
			name: "CLI repeats the default chill", path: chill, cli: Overrides{Preset: new("chill")},
			wantPreset: "chill", wantWidth: 800, wantPalette: "mono",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, err := Load("", Overrides{Preset: new(tt.wantPreset)})
			if err != nil {
				t.Fatalf("Load(%q): %v", tt.wantPreset, err)
			}

			palette := want.Render.Palette
			if tt.wantPalette != "" {
				palette, err = paletteByName(tt.wantPalette)
				if err != nil {
					t.Fatalf("paletteByName(%q): %v", tt.wantPalette, err)
				}
			}

			got, err := Load(tt.path, tt.cli)
			if err != nil {
				t.Fatalf("Load(): %v", err)
			}

			r := got.Render
			if r.Width != tt.wantWidth || r.Height != want.Render.Height || r.Iterations != want.Render.Iterations {
				t.Errorf("size and iterations = %dx%d, %d, want %dx%d, %d",
					r.Width, r.Height, r.Iterations, tt.wantWidth, want.Render.Height, want.Render.Iterations)
			}
			if !slices.Equal(r.Transformations, want.Render.Transformations) {
				t.Errorf("transformations = %+v, want %+v", r.Transformations, want.Render.Transformations)
			}
			if !slices.Equal(r.Palette, palette) {
				t.Errorf("palette = %v, want %v", r.Palette, palette)
			}
			if r.Seed != 42 || r.Threads != 3 || r.Gamma != 1.7 || r.Symmetry != 4 ||
				r.ViewportHalfExtent != 2 || r.BufferBudgetBytes != 1<<26 || got.Output != "json.png" {
				t.Errorf("independent JSON fields changed: seed=%d threads=%d gamma=%g symmetry=%d viewport=%g budget=%d output=%q",
					r.Seed, r.Threads, r.Gamma, r.Symmetry, r.ViewportHalfExtent, r.BufferBudgetBytes, got.Output)
			}
		})
	}
}

func TestRenderPresets(t *testing.T) {
	for _, name := range []string{"chill", "energy", "focus", "party"} {
		t.Run(name, func(t *testing.T) {
			cfg, err := Load("", Overrides{Preset: new(name)})
			if err != nil {
				t.Fatalf("Load(): %v", err)
			}

			r := cfg.Render
			if r.Width != 1920 || r.Height != 1080 || r.Iterations != 5_000_000 {
				t.Errorf("size and iterations = %dx%d, %d, want 1920x1080, 5000000", r.Width, r.Height, r.Iterations)
			}

			if _, err := render.Render(r); err != nil {
				t.Fatalf("render.Render(): %v", err)
			}
		})
	}
}
