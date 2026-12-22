package flame

import (
	"math"
	"strings"
	"testing"
)

func TestNewPalette(t *testing.T) {
	tests := []struct {
		name   string
		colors []RGB
	}{
		{name: "two colors with black", colors: []RGB{{}, {R: 1, G: 0.5, B: 0.25}}},
		{name: "identical colors", colors: []RGB{{B: 1}, {B: 1}}},
		{name: "all black", colors: []RGB{{}, {}, {}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPalette(tt.colors)

			if got == nil || err != nil {
				t.Errorf("NewPalette(%+v) = (%v, %v), want a palette and no error", tt.colors, got, err)
			}
		})
	}
}

func TestNewPaletteRejectsInvalidColors(t *testing.T) {
	tests := []struct {
		name   string
		colors []RGB
		want   string
	}{
		{name: "empty slice", colors: []RGB{}, want: "at least two colors"},
		{name: "one color", colors: []RGB{{}}, want: "at least two colors"},
		{name: "negative first color component", colors: []RGB{{R: -0.1}, {}}, want: "palette color 0"},
		{name: "second color component above one", colors: []RGB{{}, {G: 1.1}}, want: "palette color 1"},
		{name: "NaN in final color", colors: []RGB{{}, {G: 1}, {B: math.NaN()}}, want: "palette color 2"},
		{name: "infinite component", colors: []RGB{{}, {R: math.Inf(1)}}, want: "palette color 1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPalette(tt.colors)

			if got != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("NewPalette(%+v) = (%v, %v), want nil and an error containing %q", tt.colors, got, err, tt.want)
			}
		})
	}
}

func TestPaletteSample(t *testing.T) {
	palette, err := NewPalette([]RGB{{R: 1}, {G: 1}, {B: 1}})
	if err != nil {
		t.Fatalf("NewPalette() returned an unexpected error: %v", err)
	}

	tests := []struct {
		name  string
		index float64
		want  RGB
	}{
		{name: "first stop", index: 0, want: RGB{R: 1}},
		{name: "just above zero", index: math.Nextafter(0, 1), want: RGB{R: 1, G: 2 * math.SmallestNonzeroFloat64}},
		{name: "first segment quarter", index: 0.125, want: RGB{R: 0.75, G: 0.25}},
		{name: "first segment midpoint", index: 0.25, want: RGB{R: 0.5, G: 0.5}},
		{name: "middle stop", index: 0.5, want: RGB{G: 1}},
		{name: "second segment midpoint", index: 0.75, want: RGB{G: 0.5, B: 0.5}},
		{name: "second segment three quarters", index: 0.875, want: RGB{G: 0.25, B: 0.75}},
		{name: "just below one", index: math.Nextafter(1, 0), want: RGB{G: 0x1p-52, B: 1 - 0x1p-52}},
		{name: "last stop", index: 1, want: RGB{B: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := palette.Sample(tt.index)

			if got != tt.want || !ok {
				t.Errorf("Sample(%g) = (%+v, %t), want (%+v, true)", tt.index, got, ok, tt.want)
			}
		})
	}
}

func TestPaletteSampleInterpolatesAllComponents(t *testing.T) {
	const tolerance = 1e-12

	palette, err := NewPalette([]RGB{
		{R: 0.2, G: 0.7, B: 0.4},
		{R: 0.9, G: 0.1, B: 0.8},
	})
	if err != nil || palette == nil {
		t.Fatalf("NewPalette() = (%v, %v), want a palette and no error", palette, err)
	}

	want := RGB{R: 0.41, G: 0.52, B: 0.52}

	got, ok := palette.Sample(0.3)

	if !ok || !got.IsValid() ||
		math.Abs(got.R-want.R) > tolerance ||
		math.Abs(got.G-want.G) > tolerance ||
		math.Abs(got.B-want.B) > tolerance {
		t.Errorf("Sample(0.3) = (%+v, %t), want (%+v, true) within %g per component",
			got, ok, want, tolerance)
	}
}

func TestPaletteSampleRejectsInvalidIndices(t *testing.T) {
	palette, err := NewPalette([]RGB{{R: 1}, {B: 1}})
	if err != nil {
		t.Fatalf("NewPalette() returned an unexpected error: %v", err)
	}

	tests := []struct {
		name  string
		index float64
	}{
		{name: "just below zero", index: math.Nextafter(0, -1)},
		{name: "just above one", index: math.Nextafter(1, 2)},
		{name: "NaN", index: math.NaN()},
		{name: "positive infinity", index: math.Inf(1)},
		{name: "negative infinity", index: math.Inf(-1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := palette.Sample(tt.index)

			if got != (RGB{}) || ok {
				t.Errorf("Sample(%g) = (%+v, %t), want (RGB{}, false)", tt.index, got, ok)
			}
		})
	}
}

func TestZeroValuePalette(t *testing.T) {
	var palette Palette

	got, ok := palette.Sample(0.5)

	if got != (RGB{}) || ok {
		t.Errorf("zero-value Palette.Sample(0.5) = (%+v, %t), want (RGB{}, false)", got, ok)
	}
}

func TestNilPalette(t *testing.T) {
	var palette *Palette

	got, ok := palette.Sample(0.5)

	if got != (RGB{}) || ok {
		t.Errorf("nil Palette.Sample(0.5) = (%+v, %t), want (RGB{}, false)", got, ok)
	}
}

func TestPaletteOwnsColors(t *testing.T) {
	colors := []RGB{{R: 1}, {B: 1}}
	want := RGB{R: 0.5, B: 0.5}

	palette, err := NewPalette(colors)
	if err != nil {
		t.Fatalf("NewPalette() returned an unexpected error: %v", err)
	}

	colors[0] = RGB{G: 1}
	colors[1] = RGB{}

	got, ok := palette.Sample(0.5)

	if got != want || !ok {
		t.Errorf("Sample(0.5) after changing the source colors = (%+v, %t), want (%+v, true)", got, ok, want)
	}
}
