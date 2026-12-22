package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func decodeJSON(r io.Reader) (Overrides, error) {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()

	// Decode affine coefficients as pointers to distinguish null from zero.
	var raw *struct {
		Overrides
		AffineParams [][]*float64 `json:"affine_params"`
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
