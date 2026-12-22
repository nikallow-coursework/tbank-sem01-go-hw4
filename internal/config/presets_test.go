package config

import (
	"moodcover/internal/render"
	"slices"
	"testing"
)

func TestPresetNames(t *testing.T) {
	want := []string{"chill", "energy", "focus", "party"}

	if got := PresetNames(); !slices.Equal(got, want) {
		t.Errorf("PresetNames() = %v, want %v", got, want)
	}
}

func TestPresetByNameReturnsIndependentValues(t *testing.T) {
	first, err := presetByName("energy")
	if err != nil {
		t.Fatalf("first presetByName(): %v", err)
	}
	second, err := presetByName("energy")
	if err != nil {
		t.Fatalf("second presetByName(): %v", err)
	}

	wantWidth := *second.Width
	wantPalette := *second.Palette
	wantFn := second.Functions[0]
	wantCoeff := second.AffineParams[0][0]

	*first.Width = 1
	*first.Palette = "mono"
	first.Functions[0] = FunctionSpec{Name: "linear", Weight: 99}
	first.AffineParams[0][0] = 99

	if *second.Width != wantWidth || *second.Palette != wantPalette ||
		second.Functions[0] != wantFn || second.AffineParams[0][0] != wantCoeff {
		t.Errorf("mutating first preset affected second: width=%d palette=%q fn=%+v coeff=%g",
			*second.Width, *second.Palette, second.Functions[0], second.AffineParams[0][0])
	}
}

func TestResolvePresetLayers(t *testing.T) {
	energy := Overrides{
		Preset:             new("energy"),
		Width:              new(640),
		Seed:               new(uint64(42)),
		Threads:            new(3),
		Gamma:              new(1.7),
		Symmetry:           new(4),
		ViewportHalfExtent: new(2.0),
		Output:             new("json.png"),
		BufferBudgetBytes:  new(uint64(67108864)),
	}
	chill := Overrides{
		Width:              new(800),
		Palette:            new("mono"),
		Seed:               new(uint64(42)),
		Threads:            new(3),
		Gamma:              new(1.7),
		Symmetry:           new(4),
		ViewportHalfExtent: new(2.0),
		Output:             new("json.png"),
		BufferBudgetBytes:  new(uint64(67108864)),
	}

	tests := []struct {
		name        string
		file        Overrides
		cli         Overrides
		wantPreset  string
		wantWidth   int
		wantPalette string
	}{
		{name: "file selects energy and overrides width", file: energy, wantPreset: "energy", wantWidth: 640},
		{
			name: "CLI repeats energy", file: energy, cli: Overrides{Preset: new("energy")},
			wantPreset: "energy", wantWidth: 640,
		},
		{
			name: "CLI switches to focus", file: energy, cli: Overrides{Preset: new("focus")},
			wantPreset: "focus", wantWidth: 1920,
		},
		{
			name: "CLI fields override focus", file: energy,
			cli:        Overrides{Preset: new("focus"), Width: new(480), Palette: new("mono")},
			wantPreset: "focus", wantWidth: 480, wantPalette: "mono",
		},
		{
			name: "CLI switches back to chill", file: energy, cli: Overrides{Preset: new("chill")},
			wantPreset: "chill", wantWidth: 1920,
		},
		{
			name: "CLI repeats the default chill", file: chill, cli: Overrides{Preset: new("chill")},
			wantPreset: "chill", wantWidth: 800, wantPalette: "mono",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, err := resolve(Overrides{}, Overrides{Preset: new(tt.wantPreset)})
			if err != nil {
				t.Fatalf("resolve(%q): %v", tt.wantPreset, err)
			}

			palette := want.Render.Palette
			if tt.wantPalette != "" {
				palette, err = paletteByName(tt.wantPalette)
				if err != nil {
					t.Fatalf("paletteByName(%q): %v", tt.wantPalette, err)
				}
			}

			got, err := resolve(tt.file, tt.cli)
			if err != nil {
				t.Fatalf("resolve(): %v", err)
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
				t.Errorf("independent file fields changed: seed=%d threads=%d gamma=%g symmetry=%d viewport=%g budget=%d output=%q",
					r.Seed, r.Threads, r.Gamma, r.Symmetry, r.ViewportHalfExtent, r.BufferBudgetBytes, got.Output)
			}
		})
	}
}

func TestRenderPresets(t *testing.T) {
	for _, name := range PresetNames() {
		t.Run(name, func(t *testing.T) {
			cfg, err := resolve(Overrides{}, Overrides{Preset: new(name)})
			if err != nil {
				t.Fatalf("resolve(): %v", err)
			}

			r := cfg.Render
			if r.Width != 1920 || r.Height != 1080 || r.Iterations != 5_000_000 {
				t.Errorf("size and iterations = %dx%d, %d, want 1920x1080, 5000000", r.Width, r.Height, r.Iterations)
			}

			r.Width, r.Height, r.Iterations = 320, 180, 10_000
			if _, err := render.Render(r); err != nil {
				t.Fatalf("render.Render(): %v", err)
			}
		})
	}
}
