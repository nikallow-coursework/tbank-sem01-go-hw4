package cli

import (
	"errors"
	"fmt"
	"moodcover/internal/config"
	"strconv"
	"strings"
)

func parseThreads(value string) ([]int, error) {
	entries := strings.Split(value, ",")
	threads := make([]int, 0, len(entries))
	seen := make(map[int]bool, len(entries))

	for _, entry := range entries {
		count, err := strconv.Atoi(strings.TrimSpace(entry))
		if err != nil {
			return nil, fmt.Errorf("threads: invalid worker count %q: %w", entry, err)
		}
		if count <= 0 {
			return nil, fmt.Errorf("threads: worker count must be positive, got %d", count)
		}
		if seen[count] {
			return nil, fmt.Errorf("threads: duplicate worker count %d", count)
		}

		seen[count] = true
		threads = append(threads, count)
	}
	if !seen[1] {
		return nil, errors.New("threads must include the baseline worker count 1")
	}

	return threads, nil
}

func parseFunctions(value string) ([]config.FunctionSpec, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return []config.FunctionSpec{}, nil
	}

	entries := strings.Split(value, ",")
	functions := make([]config.FunctionSpec, len(entries))

	for i, entry := range entries {
		name, weightText, found := strings.Cut(entry, ":")
		name = strings.TrimSpace(name)

		if !found || name == "" {
			return nil, fmt.Errorf("functions[%d]: expected name:weight", i)
		}

		weight, err := strconv.ParseFloat(strings.TrimSpace(weightText), 64)
		if err != nil {
			return nil, fmt.Errorf("functions[%d]: invalid weight: %w", i, err)
		}

		functions[i] = config.FunctionSpec{
			Name:   name,
			Weight: weight,
		}
	}

	return functions, nil
}

func parseAffineParams(value string) ([][]float64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return [][]float64{}, nil
	}

	rows := strings.Split(value, ";")
	params := make([][]float64, len(rows))

	for i, row := range rows {
		parts := strings.Split(row, ",")
		coefficients := make([]float64, len(parts))

		for j, part := range parts {
			coefficient, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			if err != nil {
				return nil, fmt.Errorf("affine-params[%d][%d]: %w", i, j, err)
			}

			coefficients[j] = coefficient
		}

		params[i] = coefficients
	}

	return params, nil
}
