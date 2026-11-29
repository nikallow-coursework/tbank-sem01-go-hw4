package config

import (
	"fmt"
	"moodcover/internal/flame"
)

func paletteByName(name string) ([]flame.RGB, error) {
	switch name {
	case "warm":
		return []flame.RGB{
			{R: 0.20, G: 0.05, B: 0.45},
			{R: 0.90, G: 0.22, B: 0.42},
			{R: 1.00, G: 0.68, B: 0.22},
			{R: 1.00, G: 0.93, B: 0.75},
		}, nil
	case "cold":
		return []flame.RGB{
			{R: 0.08, G: 0.16, B: 0.48},
			{R: 0.10, G: 0.38, B: 0.88},
			{R: 0.32, G: 0.72, B: 1.00},
			{R: 0.24, G: 0.91, B: 0.80},
		}, nil
	case "neon":
		return []flame.RGB{
			{R: 0.90, G: 0.04, B: 1.00},
			{R: 0.05, G: 0.88, B: 1.00},
			{R: 0.65, G: 1.00, B: 0.05},
			{R: 1.00, G: 0.15, B: 0.28},
		}, nil
	case "pastel":
		return []flame.RGB{
			{R: 0.73, G: 0.70, B: 0.88},
			{R: 0.72, G: 0.88, B: 0.84},
			{R: 0.98, G: 0.79, B: 0.78},
			{R: 0.98, G: 0.91, B: 0.75},
		}, nil
	case "mono":
		return []flame.RGB{
			{R: 0.18, G: 0.18, B: 0.18},
			{R: 0.45, G: 0.45, B: 0.45},
			{R: 0.72, G: 0.72, B: 0.72},
			{R: 0.98, G: 0.98, B: 0.98},
		}, nil
	default:
		return nil, fmt.Errorf("unknown palette %q", name)
	}
}
