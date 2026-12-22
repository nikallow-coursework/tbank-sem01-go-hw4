package config

import (
	"cmp"
	"fmt"
	"moodcover/internal/flame"
	"moodcover/internal/render"
)

// resolve combines built-in defaults, file overrides, and CLI overrides into a Config.
func resolve(file, cli Overrides) (Config, error) {
	in, err := applyLayer(defaults(), file)
	if err != nil {
		return Config{}, fmt.Errorf("apply config: %w", err)
	}

	in, err = applyLayer(in, cli)
	if err != nil {
		return Config{}, fmt.Errorf("apply CLI overrides: %w", err)
	}

	return finalize(in)
}

// merge borrows the selected pointers and slices.
// Treat their data as read-only while assembling the configuration through finalize.
func merge(base, layer Overrides) Overrides {
	out := Overrides{
		Width:              cmp.Or(layer.Width, base.Width),
		Height:             cmp.Or(layer.Height, base.Height),
		Threads:            cmp.Or(layer.Threads, base.Threads),
		Symmetry:           cmp.Or(layer.Symmetry, base.Symmetry),
		Iterations:         cmp.Or(layer.Iterations, base.Iterations),
		Seed:               cmp.Or(layer.Seed, base.Seed),
		BufferBudgetBytes:  cmp.Or(layer.BufferBudgetBytes, base.BufferBudgetBytes),
		Gamma:              cmp.Or(layer.Gamma, base.Gamma),
		ViewportHalfExtent: cmp.Or(layer.ViewportHalfExtent, base.ViewportHalfExtent),
		Output:             cmp.Or(layer.Output, base.Output),
		Palette:            cmp.Or(layer.Palette, base.Palette),
		Preset:             cmp.Or(layer.Preset, base.Preset),
		Functions:          layer.Functions,
		AffineParams:       layer.AffineParams,
	}

	if out.Functions == nil {
		out.Functions = base.Functions
	}
	if out.AffineParams == nil {
		out.AffineParams = base.AffineParams
	}

	return out
}

func applyLayer(base, layer Overrides) (Overrides, error) {
	for i, spec := range layer.Functions {
		if !flame.IsKnownVariation(spec.Name) {
			return base, fmt.Errorf("functions[%d]: unknown variation %q", i, spec.Name)
		}
	}

	for i, row := range layer.AffineParams {
		if len(row) != 6 {
			return base, fmt.Errorf("affine-params[%d]: want 6 coefficients, got %d", i, len(row))
		}
	}

	if layer.Palette != nil {
		if _, err := paletteByName(*layer.Palette); err != nil {
			return base, err
		}
	}

	if layer.Preset != nil && *layer.Preset != *base.Preset {
		preset, err := presetByName(*layer.Preset)
		if err != nil {
			return base, err
		}

		base = merge(base, preset)
	}

	return merge(base, layer), nil
}

// finalize takes complete defaults with structurally validated layers applied.
func finalize(in Overrides) (Config, error) {
	if len(in.Functions) != len(in.AffineParams) {
		return Config{}, fmt.Errorf(
			"functions and affine-params must have the same length: got %d and %d",
			len(in.Functions), len(in.AffineParams),
		)
	}

	palette, err := paletteByName(*in.Palette)
	if err != nil {
		return Config{}, err
	}

	transformations := make([]render.TransformationSpec, len(in.Functions))
	for i, spec := range in.Functions {
		row := in.AffineParams[i]
		transformations[i] = render.TransformationSpec{
			Name:   spec.Name,
			Weight: spec.Weight,
			Affine: flame.Affine{
				A: row[0], B: row[1], C: row[2],
				D: row[3], E: row[4], F: row[5],
			},
		}
	}

	return Config{
		Render: render.Config{
			Width:              *in.Width,
			Height:             *in.Height,
			Threads:            *in.Threads,
			Symmetry:           *in.Symmetry,
			Iterations:         *in.Iterations,
			Seed:               *in.Seed,
			BufferBudgetBytes:  *in.BufferBudgetBytes,
			Gamma:              *in.Gamma,
			ViewportHalfExtent: *in.ViewportHalfExtent,
			Transformations:    transformations,
			Palette:            palette,
		},
		Output: *in.Output,
	}, nil
}
