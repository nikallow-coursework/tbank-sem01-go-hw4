package render

import (
	"errors"
	"fmt"
	"math"
	"moodcover/internal/flame"
)

// preparedTransformation holds a resolved transformation and its selection and color data.
type preparedTransformation struct {
	transform                    *flame.Transformation
	cumulativeWeight, colorIndex float64
}

// prepared owns validated computational data for read-only use during rendering.
type prepared struct {
	transformations []preparedTransformation
	palette         *flame.Palette
	viewport        viewport
	pixels, workers int
}

// prepare validates cfg and resolves its computational data before rendering starts.
func prepare(cfg Config) (*prepared, error) {
	pixels, workers, err := checkBuffers(cfg)
	if err != nil {
		return nil, err
	}

	if cfg.Threads != 1 {
		return nil, errors.New("only single-threaded rendering is supported")
	}
	if cfg.Symmetry != 1 {
		return nil, errors.New("rotational symmetry is not supported yet")
	}
	if cfg.Gamma <= 0 || math.IsNaN(cfg.Gamma) || math.IsInf(cfg.Gamma, 0) {
		return nil, errors.New("gamma must be finite and positive")
	}

	v, err := newViewport(cfg.Width, cfg.Height, cfg.ViewportHalfExtent)
	if err != nil {
		return nil, err
	}

	transformations, err := prepareTransformations(cfg.Transformations)
	if err != nil {
		return nil, err
	}

	palette, err := flame.NewPalette(cfg.Palette)
	if err != nil {
		return nil, err
	}

	return &prepared{
		transformations: transformations,
		palette:         palette,
		viewport:        v,
		pixels:          pixels,
		workers:         workers,
	}, nil
}

// prepareTransformations resolves variations and builds strictly increasing cumulative weights.
// Subnormal totals are scaled without changing relative weights.
// Color indices follow the original transformation order, independently of the weights.
func prepareTransformations(specs []TransformationSpec) ([]preparedTransformation, error) {
	if len(specs) == 0 {
		return nil, errors.New("transformations must not be empty")
	}

	transformations := make([]preparedTransformation, len(specs))
	last := len(specs) - 1
	var total float64

	for i, spec := range specs {
		if spec.Weight <= 0 || math.IsNaN(spec.Weight) || math.IsInf(spec.Weight, 0) {
			return nil, fmt.Errorf("transformations[%d].weight must be finite and positive", i)
		}

		next := total + spec.Weight
		if math.IsInf(next, 0) || next <= total {
			return nil, fmt.Errorf(
				"transformations[%d].weight must yield a finite and strictly increasing cumulative weight",
				i,
			)
		}

		transform, err := flame.NewTransformation(spec.Affine, spec.Name)
		if err != nil {
			return nil, fmt.Errorf("transformations[%d]: %w", i, err)
		}

		colorIndex := 0.5
		if last > 0 {
			colorIndex = float64(i) / float64(last)
		}

		transformations[i] = preparedTransformation{
			transform:        transform,
			cumulativeWeight: next,
			colorIndex:       colorIndex,
		}
		total = next
	}

	// Scale subnormal cumulative weights to preserve selection interval resolution.
	if total < 0x1p-1022 {
		for i := range transformations {
			transformations[i].cumulativeWeight *= 0x1p1022
		}
	}

	return transformations, nil
}
