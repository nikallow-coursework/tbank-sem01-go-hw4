package render

import (
	"image"
	"math"
	"moodcover/internal/flame"
	"slices"
	"strings"
	"testing"
)

func TestNormalizeDensityAndGamma(t *testing.T) {
	h := histogram{
		{},
		{hits: 1, red: 1, green: 0.5},
		{hits: 3, red: 1, green: 1, blue: 1},
	}
	tests := []struct {
		name  string
		gamma float64
		want  []byte
	}{
		{name: "identity gamma", gamma: 1, want: []byte{0, 0, 0, 255, 128, 64, 0, 255, 85, 85, 85, 255}},
		{name: "brighter", gamma: 2, want: []byte{0, 0, 0, 255, 180, 90, 0, 255, 85, 85, 85, 255}},
		{name: "darker", gamma: 0.5, want: []byte{0, 0, 0, 255, 64, 32, 0, 255, 85, 85, 85, 255}},
		{
			name: "smallest gamma", gamma: math.SmallestNonzeroFloat64,
			want: []byte{0, 0, 0, 255, 0, 0, 0, 255, 85, 85, 85, 255},
		},
		{
			name: "largest gamma", gamma: math.MaxFloat64,
			want: []byte{0, 0, 0, 255, 255, 128, 0, 255, 85, 85, 85, 255},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(h)

			got, err := normalize(h, 3, 1, tt.gamma)

			if err != nil || got == nil {
				t.Fatalf("normalize(gamma=%g) = (%v, %v), want an image", tt.gamma, got, err)
			}
			if want := image.Rect(0, 0, 3, 1); got.Bounds() != want {
				t.Errorf("Bounds() = %v, want %v", got.Bounds(), want)
			}
			if !slices.Equal(got.Pix, tt.want) {
				t.Errorf("Pix = %v, want %v", got.Pix, tt.want)
			}
			if !slices.Equal(h, before) {
				t.Errorf("histogram after normalize = %+v, want %+v", h, before)
			}
		})
	}
}

func TestNormalizeSingleHit(t *testing.T) {
	h := make(histogram, 4)
	h.add(3, flame.RGB{R: 0.5, G: 0.25, B: 1})
	want := []byte{
		0, 0, 0, 255,
		0, 0, 0, 255,
		0, 0, 0, 255,
		128, 64, 255, 255,
	}

	got, err := normalize(h, 2, 2, 0.5)

	if err != nil || got == nil {
		t.Fatalf("normalize() = (%v, %v), want an image", got, err)
	}
	if !slices.Equal(got.Pix, want) {
		t.Errorf("Pix = %v, want %v", got.Pix, want)
	}
}

func TestNormalizeRejectsInvisibleImages(t *testing.T) {
	tests := []struct {
		name string
		h    histogram
		want string
	}{
		{name: "no hits", h: histogram{{}}, want: "histogram has no hits"},
		{name: "black hit", h: histogram{{hits: 1}}, want: "all pixels are black after quantization"},
		{
			name: "quantized to black",
			h:    histogram{{hits: 1, red: 1.0 / 1024, green: 1.0 / 1024, blue: 1.0 / 1024}},
			want: "all pixels are black after quantization",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalize(tt.h, 1, 1, 1)

			if got != nil || err == nil || !strings.Contains(err.Error(), "empty image: "+tt.want) {
				t.Errorf("normalize() = (%v, %v), want nil and an empty image error containing %q", got, err, tt.want)
			}
		})
	}
}

func TestNormalizeRejectsHistogramSizeMismatch(t *testing.T) {
	h := histogram{{hits: 1, red: 1}}

	got, err := normalize(h, 2, 1, 1)

	if got != nil || err == nil || !strings.Contains(err.Error(), "histogram") {
		t.Errorf("normalize() = (%v, %v), want nil and a histogram size error", got, err)
	}
}

func TestNormalizeMaximumHitCount(t *testing.T) {
	h := histogram{{hits: math.MaxUint64, red: float64(math.MaxUint64)}}
	want := []byte{255, 0, 0, 255}

	got, err := normalize(h, 1, 1, 2)

	if err != nil || got == nil {
		t.Fatalf("normalize() = (%v, %v), want an image", got, err)
	}
	if !slices.Equal(got.Pix, want) {
		t.Errorf("Pix = %v, want %v", got.Pix, want)
	}
}
