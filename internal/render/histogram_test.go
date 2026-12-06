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

func TestHistogramMerge(t *testing.T) {
	h := histogram{{hits: 2, red: 1, green: 2, blue: 3}, {}}
	other := histogram{{hits: 3, red: 4, green: 5, blue: 6}, {hits: 1, red: 7, green: 8, blue: 9}}
	original := slices.Clone(other)
	want := histogram{{hits: 5, red: 5, green: 7, blue: 9}, {hits: 1, red: 7, green: 8, blue: 9}}

	h.merge(other)

	if !slices.Equal(h, want) || !slices.Equal(other, original) {
		t.Errorf("merge = %+v, source = %+v", h, other)
	}
}
