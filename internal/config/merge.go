package config

import (
	"cmp"
	"errors"
	"fmt"
	"moodcover/internal/flame"
	"moodcover/internal/render"
)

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

func validateLayer(layer Overrides) error {
	for i, spec := range layer.Functions {
		if !flame.IsKnownVariation(spec.Name) {
			return fmt.Errorf("functions[%d]: unknown variation %q", i, spec.Name)
		}
	}

	for i, row := range layer.AffineParams {
		if len(row) != 6 {
			return fmt.Errorf("affine-params[%d]: want 6 coefficients, got %d", i, len(row))
		}
	}

	return nil
}

func applyLayer(base, layer Overrides) (Overrides, error) {
	if err := validateLayer(layer); err != nil {
		return base, err
	}

	return merge(base, layer), nil
}

func validateCompleteness(in Overrides) error {
	switch {
	case in.Width == nil:
		return errors.New("missing width")
	case in.Height == nil:
		return errors.New("missing height")
	case in.Threads == nil:
		return errors.New("missing threads")
	case in.Symmetry == nil:
		return errors.New("missing symmetry")
	case in.Iterations == nil:
		return errors.New("missing iterations")
	case in.Seed == nil:
		return errors.New("missing seed")
	case in.BufferBudgetBytes == nil:
		return errors.New("missing buffer-budget-bytes")
	case in.Gamma == nil:
		return errors.New("missing gamma")
	case in.ViewportHalfExtent == nil:
		return errors.New("missing viewport-half-extent")
	case in.Output == nil:
		return errors.New("missing output")
	case in.Functions == nil:
		return errors.New("missing functions")
	case in.AffineParams == nil:
		return errors.New("missing affine-params")
	}

	return nil
}

func finalize(in Overrides) (Config, error) {
	if err := validateCompleteness(in); err != nil {
		return Config{}, err
	}
	if len(in.Functions) != len(in.AffineParams) {
		return Config{}, fmt.Errorf(
			"functions and affine-params must have the same length: got %d and %d",
			len(in.Functions), len(in.AffineParams),
		)
	}
	if err := validateLayer(in); err != nil {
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
			Palette:            defaultPalette(),
		},
		Output: *in.Output,
	}, nil
}
