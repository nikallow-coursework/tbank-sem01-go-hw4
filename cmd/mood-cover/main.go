// Command mood-cover generates fractal flame PNG images.
package main

import (
	"fmt"
	"moodcover/internal/flame"
	"moodcover/internal/output"
	"moodcover/internal/render"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	const outputPath = "result.png"

	cfg := render.Config{
		Width:              1920,
		Height:             1080,
		Iterations:         2_000_000,
		Threads:            1,
		Seed:               5,
		Gamma:              2.2,
		Symmetry:           1,
		ViewportHalfExtent: 1.25,
		BufferBudgetBytes:  1 << 30,
		Transformations: []render.TransformationSpec{
			{
				Name:   "linear",
				Weight: 1,
				Affine: flame.Affine{A: 0.5, C: -0.9, E: 0.5, F: -0.5},
			},
			{
				Name:   "linear",
				Weight: 1,
				Affine: flame.Affine{A: 0.5, C: 0.9, E: 0.5, F: -0.5},
			},
			{
				Name:   "sinusoidal",
				Weight: 1,
				Affine: flame.Affine{A: 0.5, E: 0.5, F: 0.8},
			},
		},
		Palette: []flame.RGB{
			{R: 0.20, G: 0.05, B: 0.45},
			{R: 0.90, G: 0.22, B: 0.42},
			{R: 1.00, G: 0.68, B: 0.22},
			{R: 1.00, G: 0.93, B: 0.75},
		},
	}

	img, err := render.Render(cfg)
	if err != nil {
		return fmt.Errorf("render: %w", err)
	}

	if err := output.SavePNG(outputPath, img); err != nil {
		return err
	}

	fmt.Printf("Saved %s\n", outputPath)

	return nil
}
