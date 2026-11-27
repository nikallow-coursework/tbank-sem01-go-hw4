package render

import (
	"moodcover/internal/flame"
	"testing"
)

func validConfig() Config {
	return Config{
		Width:              4,
		Height:             4,
		Iterations:         8,
		Threads:            1,
		Symmetry:           1,
		Seed:               42,
		Gamma:              1,
		ViewportHalfExtent: 1,
		BufferBudgetBytes:  1 << 20,
		Transformations: []TransformationSpec{
			{Name: "linear", Weight: 1, Affine: flame.Affine{A: 1, E: 1}},
		},
		Palette: []flame.RGB{{R: 1}, {B: 1}},
	}
}

func requirePrepared(t *testing.T, cfg Config) *prepared {
	t.Helper()

	got, err := prepare(cfg)
	if got == nil || err != nil {
		t.Fatalf("prepare() = (%v, %v), want prepared data and no error", got, err)
	}

	return got
}
