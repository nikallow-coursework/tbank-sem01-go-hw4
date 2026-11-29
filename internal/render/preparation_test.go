package render

import (
	"math"
	"moodcover/internal/flame"
	"reflect"
	"strings"
	"testing"
)

func TestPrepare(t *testing.T) {
	cfg := validConfig()
	cfg.Width, cfg.Height = 4, 2
	cfg.Symmetry = 4
	cfg.ViewportHalfExtent = 2
	cfg.Transformations = []TransformationSpec{
		{Name: "linear", Weight: 2, Affine: flame.Affine{A: 1, C: 1, E: 1}},
		{Name: "linear", Weight: 3, Affine: flame.Affine{A: 1, E: 1, F: 2}},
		{Name: "linear", Weight: 5, Affine: flame.Affine{A: -1, E: 1}},
		{Name: "horseshoe", Weight: 4, Affine: flame.Affine{A: 1, C: 1, E: 1, F: 3}},
	}
	point := flame.Point{X: 2, Y: 1}
	wantTransformations := []struct {
		weight, colorIndex float64
		point              flame.Point
	}{
		{weight: 2, colorIndex: 0, point: flame.Point{X: 3, Y: 1}},
		{weight: 5, colorIndex: 1.0 / 3, point: flame.Point{X: 2, Y: 3}},
		{weight: 10, colorIndex: 2.0 / 3, point: flame.Point{X: -2, Y: 1}},
		{weight: 14, colorIndex: 1, point: flame.Point{X: -1.4, Y: 4.8}},
	}

	got := requirePrepared(t, cfg)

	if got.pixels != 8 || got.workers != 1 {
		t.Errorf("prepared pixels, workers = (%d, %d), want (8, 1)", got.pixels, got.workers)
	}
	if len(got.rotations) != 3 {
		t.Errorf("prepared %d rotations for symmetry 4, want 3", len(got.rotations))
	}
	if index, ok := got.viewport.index(flame.Point{X: -2, Y: 1}); index != 1 || !ok {
		t.Errorf("prepared viewport mapped (-2, 1) to (%d, %t), want (1, true)", index, ok)
	}
	wantColor := flame.RGB{R: 0.75, B: 0.25}
	if color, ok := got.palette.Sample(0.25); color != wantColor || !ok {
		t.Errorf("prepared palette sampled at 0.25 = (%+v, %t), want (%+v, true)", color, ok, wantColor)
	}
	if len(got.transformations) != len(wantTransformations) {
		t.Fatalf("prepared %d transformations, want %d", len(got.transformations), len(wantTransformations))
	}

	for i, want := range wantTransformations {
		entry := got.transformations[i]
		if entry.cumulativeWeight != want.weight || entry.colorIndex != want.colorIndex {
			t.Errorf("transformation %d has cumulative weight %g and color index %g, want %g and %g",
				i, entry.cumulativeWeight, entry.colorIndex, want.weight, want.colorIndex)
		}

		transformed, ok := entry.transform.Apply(point)
		const tolerance = 1e-14
		if !ok || !(math.Abs(transformed.X-want.point.X) <= tolerance &&
			math.Abs(transformed.Y-want.point.Y) <= tolerance) {
			t.Errorf("transformation %d applied to %+v = (%+v, %t), want (%+v, true)", i, point, transformed, ok, want.point)
		}
	}
}

func TestPrepareSingleTransformation(t *testing.T) {
	for _, tt := range []struct {
		name             string
		weight           float64
		cumulativeWeight float64
	}{
		{name: "ordinary weight", weight: 3, cumulativeWeight: 3},
		{name: "smallest positive weight", weight: math.SmallestNonzeroFloat64, cumulativeWeight: 0x1p-52},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Transformations[0].Weight = tt.weight

			got := requirePrepared(t, cfg)

			if len(got.transformations) != 1 {
				t.Fatalf("prepared %d transformations, want 1", len(got.transformations))
			}
			entry := got.transformations[0]
			if entry.cumulativeWeight != tt.cumulativeWeight || entry.colorIndex != 0.5 {
				t.Errorf("single transformation has cumulative weight %g and color index %g, want %g and 0.5",
					entry.cumulativeWeight, entry.colorIndex, tt.cumulativeWeight)
			}
		})
	}
}

func TestPreparedOwnsItsData(t *testing.T) {
	cfg := validConfig()
	point := flame.Point{X: 0.5, Y: -0.5}
	wantColor := flame.RGB{R: 0.5, B: 0.5}

	got := requirePrepared(t, cfg)

	if original := validConfig(); !reflect.DeepEqual(cfg, original) {
		t.Fatalf("prepare changed the input config to %+v, want %+v", cfg, original)
	}

	cfg.Transformations[0].Weight = 99
	cfg.Transformations[0].Name = "swirl"
	cfg.Transformations[0].Affine.C = 3
	cfg.Palette[0] = flame.RGB{G: 1}

	entry := got.transformations[0]
	if entry.cumulativeWeight != 1 || entry.colorIndex != 0.5 {
		t.Errorf("single transformation has cumulative weight %g and color index %g, want 1 and 0.5",
			entry.cumulativeWeight, entry.colorIndex)
	}
	if transformed, ok := entry.transform.Apply(point); transformed != point || !ok {
		t.Errorf("prepared transformation applied to %+v = (%+v, %t), want (%+v, true)", point, transformed, ok, point)
	}
	if color, ok := got.palette.Sample(0.5); color != wantColor || !ok {
		t.Errorf("prepared palette sampled at 0.5 = (%+v, %t), want (%+v, true)", color, ok, wantColor)
	}
}

func TestPrepareRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Config)
		want   string
	}{
		{name: "empty transformations", change: func(c *Config) { c.Transformations = nil }, want: "transformations must not be empty"},
		{
			name: "unknown variation",
			change: func(c *Config) {
				c.Transformations = append(c.Transformations, TransformationSpec{Name: "spiral", Weight: 1})
			},
			want: "transformations[1]: unknown variation",
		},
		{name: "empty name", change: func(c *Config) { c.Transformations[0].Name = "" }, want: "transformations[0]: unknown variation"},
		{name: "invalid affine", change: func(c *Config) { c.Transformations[0].Affine.E = math.NaN() }, want: "transformations[0]: affine"},
		{name: "empty palette", change: func(c *Config) { c.Palette = nil }, want: "palette requires"},
		{name: "single color", change: func(c *Config) { c.Palette = c.Palette[:1] }, want: "palette requires"},
		{name: "invalid color", change: func(c *Config) { c.Palette[1].R = 2 }, want: "palette color 1"},
		{name: "zero gamma", change: func(c *Config) { c.Gamma = 0 }, want: "gamma"},
		{name: "negative gamma", change: func(c *Config) { c.Gamma = -1 }, want: "gamma"},
		{name: "NaN gamma", change: func(c *Config) { c.Gamma = math.NaN() }, want: "gamma"},
		{name: "positive infinite gamma", change: func(c *Config) { c.Gamma = math.Inf(1) }, want: "gamma"},
		{name: "negative infinite gamma", change: func(c *Config) { c.Gamma = math.Inf(-1) }, want: "gamma"},
		{name: "invalid viewport extent", change: func(c *Config) { c.ViewportHalfExtent = 0 }, want: "viewport half-extent"},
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
		{
			name: "multiple threads with one active worker",
			change: func(c *Config) {
				c.Threads, c.Iterations = 2, 1
			},
			want: "only single-threaded rendering",
		},
		{name: "zero symmetry", change: func(c *Config) { c.Symmetry = 0 }, want: "symmetry must be positive"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.change(&cfg)

			got, err := prepare(cfg)

			assertPrepareError(t, got, err, tt.want)
		})
	}
}

func TestPrepareRejectsInvalidWeights(t *testing.T) {
	const (
		invalidWeight = "must be finite and positive"
		invalidSum    = "must yield a finite and strictly increasing cumulative weight"
	)
	tests := []struct {
		name          string
		first, second float64
		want          string
	}{
		{name: "zero", first: 1, second: 0, want: invalidWeight},
		{name: "negative", first: 1, second: -1, want: invalidWeight},
		{name: "NaN", first: 1, second: math.NaN(), want: invalidWeight},
		{name: "positive infinity", first: 1, second: math.Inf(1), want: invalidWeight},
		{name: "negative infinity", first: 1, second: math.Inf(-1), want: invalidWeight},
		{name: "overflowing sum", first: math.MaxFloat64, second: math.MaxFloat64, want: invalidSum},
		{name: "rounded away interval", first: 1e20, second: 1, want: invalidSum},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Transformations = append(cfg.Transformations, cfg.Transformations[0])
			cfg.Transformations[0].Weight = tt.first
			cfg.Transformations[1].Weight = tt.second

			got, err := prepare(cfg)

			assertPrepareError(t, got, err, "transformations[1].weight "+tt.want)
		})
	}
}

func assertPrepareError(t *testing.T, got *prepared, err error, want string) {
	t.Helper()

	if got != nil || err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("prepare() = (%v, %v), want nil and an error containing %q", got, err, want)
	}
}
