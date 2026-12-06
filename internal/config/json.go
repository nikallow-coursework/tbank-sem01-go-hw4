package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type rawFunction struct {
	Name   *string  `json:"name"`
	Weight *float64 `json:"weight"`
}

func decodeJSON(r io.Reader) (Overrides, error) {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()

	// Decode functions and affine coefficients via pointers to distinguish missing or null from zero values.
	var raw *struct {
		Overrides
		Functions    []*rawFunction `json:"functions"`
		AffineParams [][]*float64   `json:"affine_params"`
	}

	if err := decoder.Decode(&raw); err != nil {
		return Overrides{}, err
	}
	if raw == nil {
		return Overrides{}, errors.New("configuration must be a JSON object")
	}

	var extra json.RawMessage
	err := decoder.Decode(&extra)
	if err == nil {
		return Overrides{}, errors.New("unexpected JSON value after configuration")
	}
	if !errors.Is(err, io.EOF) {
		return Overrides{}, fmt.Errorf("unexpected data after configuration: %w", err)
	}

	layer := raw.Overrides

	if raw.Functions != nil {
		layer.Functions = make([]FunctionSpec, len(raw.Functions))

		for i, fn := range raw.Functions {
			if fn == nil {
				return Overrides{}, fmt.Errorf("functions[%d]: expected an object", i)
			}
			if fn.Name == nil {
				return Overrides{}, fmt.Errorf("functions[%d].name: expected a string", i)
			}
			if fn.Weight == nil {
				return Overrides{}, fmt.Errorf("functions[%d].weight: expected a number", i)
			}

			layer.Functions[i] = FunctionSpec{
				Name:   *fn.Name,
				Weight: *fn.Weight,
			}
		}
	}

	if raw.AffineParams != nil {
		layer.AffineParams = make([][]float64, len(raw.AffineParams))

		for i, row := range raw.AffineParams {
			coefficients := make([]float64, len(row))

			for j, value := range row {
				if value == nil {
					return Overrides{}, fmt.Errorf("affine_params[%d][%d]: expected a number", i, j)
				}

				coefficients[j] = *value
			}

			layer.AffineParams[i] = coefficients
		}
	}

	return layer, nil
}
