package render

import (
	"image"
	"math"
	"moodcover/internal/flame"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	for _, threads := range []int{1, 2, 4, 8} {
		t.Run(strconv.Itoa(threads), func(t *testing.T) {
			cfg := validConfig()
			cfg.Threads = threads
			wantBounds := image.Rect(0, 0, cfg.Width, cfg.Height)
			wantBytes := cfg.Width * cfg.Height * 4

			img, err := Render(cfg)

			if img == nil || err != nil {
				t.Fatalf("Render() = (%v, %v), want an image and no error", img, err)
			}
			if bounds := img.Bounds(); bounds != wantBounds {
				t.Errorf("bounds = %v, want %v", bounds, wantBounds)
			}
			if len(img.Pix) != wantBytes {
				t.Fatalf("len(Pix) = %d, want %d", len(img.Pix), wantBytes)
			}

			var visible, chromatic bool
			for i := 0; i < len(img.Pix); i += 4 {
				r, g, b, a := img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]
				if a != 255 {
					t.Errorf("pixel %d alpha = %d, want 255", i/4, a)
				}
				visible = visible || r != 0 || g != 0 || b != 0
				chromatic = chromatic || r != g || g != b
			}
			if !visible || !chromatic {
				t.Errorf("image has visible pixels = %t and chromatic pixels = %t, want both", visible, chromatic)
			}
		})
	}
}

func TestRenderReproducibility(t *testing.T) {
	cfg := validConfig()
	cfg.Width, cfg.Height = 48, 32
	cfg.Iterations = 512
	cfg.Gamma = 2.2
	cfg.Transformations = []TransformationSpec{
		{Name: "linear", Weight: 1, Affine: flame.Affine{A: 0.5, C: -0.5, E: 0.5, F: -0.4}},
		{Name: "linear", Weight: 2, Affine: flame.Affine{A: 0.5, C: 0.5, E: 0.5, F: -0.4}},
		{Name: "linear", Weight: 3, Affine: flame.Affine{A: 0.5, E: 0.5, F: 0.6}},
	}
	cfg.Palette = []flame.RGB{{R: 1}, {G: 1}, {B: 1}}

	for _, threads := range []int{1, 2, 4, 8} {
		for _, k := range []int{1, 3} {
			t.Run("symmetry "+strconv.Itoa(k), func(t *testing.T) {
				cfg.Threads = threads
				cfg.Symmetry = k

				var images [3]*image.RGBA
				for i, seed := range [...]uint64{42, 43, 42} {
					cfg.Seed = seed

					img, err := Render(cfg)
					if img == nil || err != nil {
						t.Fatalf("Render() with seed %d = (%v, %v), want an image and no error", seed, img, err)
					}
					images[i] = img
				}

				if !slices.Equal(images[0].Pix, images[2].Pix) {
					t.Error("both renders with seed 42 must produce equal pixel buffers")
				}
				if slices.Equal(images[0].Pix, images[1].Pix) {
					t.Error("renders with seeds 42 and 43 produced equal pixel buffers")
				}
			})
		}
	}
}

func TestRenderRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Config)
		want   string
	}{
		{name: "invalid width", change: func(c *Config) { c.Width = 0 }, want: "dimensions"},
		{name: "insufficient budget", change: func(c *Config) { c.BufferBudgetBytes = 1 }, want: "exceeding budget"},
		{
			name: "unrepresentable histogram",
			change: func(c *Config) {
				c.Width, c.Height = math.MaxInt/32+1, 1
				c.BufferBudgetBytes = math.MaxUint64
			},
			want: "histogram buffer size overflows",
		},
		{name: "invalid viewport extent", change: func(c *Config) { c.ViewportHalfExtent = 0 }, want: "half-extent"},
		{name: "empty transformations", change: func(c *Config) { c.Transformations = nil }, want: "transformations"},
		{name: "unknown variation", change: func(c *Config) { c.Transformations[0].Name = "spiral" }, want: "unknown variation"},
		{name: "invalid affine", change: func(c *Config) { c.Transformations[0].Affine.E = math.NaN() }, want: "affine"},
		{name: "invalid color", change: func(c *Config) { c.Palette[1].R = 2 }, want: "palette"},
	}

	for _, tt := range tests {
		for _, threads := range []int{1, 4} {
			t.Run(tt.name, func(t *testing.T) {
				cfg := validConfig()
				cfg.Threads = threads
				tt.change(&cfg)

				img, err := Render(cfg)

				if img != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Errorf("Render() = (%v, %v), want nil and an error containing %q", img, err, tt.want)
				}
			})
		}
	}
}

func TestRenderRejectsInvalidGamma(t *testing.T) {
	for _, gamma := range []float64{0, -1, math.NaN(), math.Inf(-1), math.Inf(1)} {
		t.Run(strconv.FormatFloat(gamma, 'g', -1, 64), func(t *testing.T) {
			cfg := validConfig()
			cfg.Gamma = gamma

			img, err := Render(cfg)

			if img != nil || err == nil || !strings.Contains(err.Error(), "gamma") {
				t.Errorf("Render() with gamma %g = (%v, %v), want nil and a gamma error", gamma, img, err)
			}
		})
	}
}

func TestRenderRejectsInvisibleImages(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Config)
		want   string
	}{
		{
			name: "no hits",
			change: func(c *Config) {
				c.Transformations[0] = TransformationSpec{Name: "spherical", Weight: 1}
			},
			want: "histogram has no hits",
		},
		{
			name:   "black palette",
			change: func(c *Config) { c.Palette = []flame.RGB{{}, {}} },
			want:   "all pixels are black",
		},
	}

	for _, tt := range tests {
		for _, threads := range []int{1, 4} {
			t.Run(tt.name, func(t *testing.T) {
				cfg := validConfig()
				cfg.Threads = threads
				tt.change(&cfg)

				img, err := Render(cfg)

				if img != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Errorf("Render() = (%v, %v), want nil and an error containing %q", img, err, tt.want)
				}
			})
		}
	}
}

func TestRenderNonlinearTransformation(t *testing.T) {
	cfg := validConfig()
	cfg.Transformations[0] = TransformationSpec{
		Name:   "sinusoidal",
		Weight: 1,
		Affine: flame.Affine{C: 0.5, F: 0.5},
	}
	cfg.Palette = []flame.RGB{{G: 1}, {G: 1}}
	tests := []struct {
		k          int
		wantPixels []int
	}{
		{k: 1, wantPixels: []int{6}},
		{k: 4, wantPixels: []int{5, 6, 9, 10}},
	}

	for _, tt := range tests {
		t.Run("symmetry "+strconv.Itoa(tt.k), func(t *testing.T) {
			cfg.Symmetry = tt.k

			want := make([]byte, 4*16)
			for i := 3; i < len(want); i += 4 {
				want[i] = 255
			}
			for _, pixel := range tt.wantPixels {
				want[4*pixel+1] = 255
			}

			img, err := Render(cfg)

			if img == nil || err != nil {
				t.Fatalf("Render() = (%v, %v), want an image and no error", img, err)
			}
			if !slices.Equal(img.Pix, want) {
				t.Errorf("Pix = %v, want %v", img.Pix, want)
			}
		})
	}
}
