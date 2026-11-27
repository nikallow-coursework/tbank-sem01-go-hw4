package render

import (
	"moodcover/internal/flame"
	"slices"
	"testing"
)

func TestHistogramAdd(t *testing.T) {
	h := make(histogram, 6)
	want := histogram{
		{},
		{},
		{hits: 1, blue: 0.5},
		{hits: 2, red: 1.5, green: 0.75, blue: 0.125},
		{},
		{hits: 1},
	}

	h.add(2, flame.RGB{B: 0.5})

	h.add(3, flame.RGB{R: 1, G: 0.25})
	h.add(3, flame.RGB{R: 0.5, G: 0.5, B: 0.125})

	h.add(5, flame.RGB{})

	if !slices.Equal(h, want) {
		t.Errorf("histogram = %+v, want %+v", h, want)
	}
}
