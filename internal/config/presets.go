package config

import "fmt"

const (
	defaultPreset           = "chill"
	defaultWidth            = 1920
	defaultHeight           = 1080
	defaultIterations int64 = 5_000_000
)

func presetByName(name string) (Overrides, error) {
	switch name {
	case defaultPreset:
		return chillPreset(), nil
	case "energy":
		return Overrides{
			Width:      new(defaultWidth),
			Height:     new(defaultHeight),
			Iterations: new(defaultIterations),
			Palette:    new("cold"),
			Functions: []FunctionSpec{
				{Name: "swirl", Weight: 1.0},
				{Name: "swirl", Weight: 1.0},
				{Name: "linear", Weight: 0.65},
				{Name: "sinusoidal", Weight: 0.4},
			},
			AffineParams: [][]float64{
				{0.65, 0, 0.48, 0, 0.65, 0.12},
				{0.64, 0, -0.48, 0, 0.64, -0.12},
				{0.48, -0.21, 0.18, 0.21, 0.48, -0.48},
				{0.55, 0, 0, 0, 0.55, 0.55},
			},
		}, nil
	case "focus":
		return Overrides{
			Width:      new(defaultWidth),
			Height:     new(defaultHeight),
			Iterations: new(defaultIterations),
			Palette:    new("pastel"),
			Functions: []FunctionSpec{
				{Name: "linear", Weight: 1.0},
				{Name: "linear", Weight: 1.0},
				{Name: "linear", Weight: 1.0},
				{Name: "linear", Weight: 1.0},
				{Name: "linear", Weight: 1.0},
			},
			AffineParams: [][]float64{
				{1.0 / 3.0, 0, -0.75, 0, 1.0 / 3.0, 0},
				{1.0 / 3.0, 0, 0, 0, 1.0 / 3.0, 0.75},
				{1.0 / 3.0, 0, 0.75, 0, 1.0 / 3.0, 0},
				{1.0 / 3.0, 0, 0, 0, 1.0 / 3.0, -0.75},
				{1.0 / 3.0, 0, 0, 0, 1.0 / 3.0, 0},
			},
		}, nil
	case "party":
		return Overrides{
			Width:      new(defaultWidth),
			Height:     new(defaultHeight),
			Iterations: new(defaultIterations),
			Palette:    new("neon"),
			Functions: []FunctionSpec{
				{Name: "polar", Weight: 1.0},
				{Name: "sinusoidal", Weight: 1.0},
				{Name: "heart", Weight: 0.8},
				{Name: "linear", Weight: 0.55},
			},
			AffineParams: [][]float64{
				{0.65, -0.18, 0.35, 0.18, 0.65, 0.45},
				{0.85, 0.22, -0.65, -0.22, 0.85, -0.25},
				{0.60, -0.20, 0.55, 0.20, 0.60, -0.35},
				{0.50, 0.25, 0, -0.25, 0.50, 0.55},
			},
		}, nil
	default:
		return Overrides{}, fmt.Errorf("unknown preset %q", name)
	}
}

func chillPreset() Overrides {
	return Overrides{
		Width:      new(defaultWidth),
		Height:     new(defaultHeight),
		Iterations: new(defaultIterations),
		Palette:    new("warm"),
		Functions: []FunctionSpec{
			{Name: "linear", Weight: 0.5},
			{Name: "linear", Weight: 0.5},
		},
		AffineParams: [][]float64{
			{0.5, -0.5, -0.25, 0.5, 0.5, 0.25},
			{-0.5, -0.5, 0.25, 0.5, -0.5, 0.25},
		},
	}
}
