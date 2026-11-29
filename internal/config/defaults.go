package config

import "moodcover/internal/flame"

func defaults() Overrides {
	return Overrides{
		Width:              new(1920),
		Height:             new(1080),
		Threads:            new(1),
		Symmetry:           new(1),
		Iterations:         new(int64(2500)),
		Seed:               new(uint64(5)),
		BufferBudgetBytes:  new(uint64(1 << 30)),
		Gamma:              new(2.2),
		ViewportHalfExtent: new(1.25),
		Output:             new("result.png"),
		Functions: []FunctionSpec{
			{Name: "linear", Weight: 1},
			{Name: "linear", Weight: 1},
			{Name: "sinusoidal", Weight: 1},
		},
		AffineParams: [][]float64{
			{0.5, 0, -0.9, 0, 0.5, -0.5},
			{0.5, 0, 0.9, 0, 0.5, -0.5},
			{0.5, 0, 0, 0, 0.5, 0.8},
		},
	}
}

func defaultPalette() []flame.RGB {
	return []flame.RGB{
		{R: 0.20, G: 0.05, B: 0.45},
		{R: 0.90, G: 0.22, B: 0.42},
		{R: 1.00, G: 0.68, B: 0.22},
		{R: 1.00, G: 0.93, B: 0.75},
	}
}
