package config

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const nullJSONOverrides = `{
	"width":null, "height":null, "threads":null, "symmetry":null,
	"iterations":null, "seed":null, "buffer_budget_bytes":null,
	"gamma":null, "viewport_half_extent":null, "output":null,
	"functions":null, "affine_params":null
}`

func TestDecodeJSONRejectsInvalidDocuments(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "malformed object", input: `{"width":640,}`},
		{name: "null root", input: "null"},
		{name: "array root", input: "[]"},
		{name: "second value is null", input: "{} null"},
		{name: "invalid trailing data", input: "{} !"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeJSON(strings.NewReader(tt.input))

			if err == nil {
				t.Errorf("decodeJSON(%q) succeeded, want an error", tt.input)
			}
		})
	}
}

func TestDecodeJSONRejectsUnknownFields(t *testing.T) {
	for _, input := range []string{
		`{"threads":2,"extra":1}`,
		`{"functions":[{"name":"linear","weight":1,"extra":1}]}`,
	} {
		_, err := decodeJSON(strings.NewReader(input))

		if err == nil {
			t.Errorf("decodeJSON(%q) succeeded, want an unknown field error", input)
		}
	}
}

func TestLoadWrapsJSONTypeError(t *testing.T) {
	for _, tt := range []struct {
		field     string
		input     string
		wantValue string
	}{
		{field: "seed", input: `{"seed":18446744073709551616}`, wantValue: "number 18446744073709551616"},
		{field: "width", input: `{"width":"640"}`, wantValue: "string"},
	} {
		t.Run(tt.field, func(t *testing.T) {
			path := writeJSONConfig(t, tt.input)

			_, err := Load(path, Overrides{})

			if typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err); !ok || typeErr.Value != tt.wantValue {
				t.Errorf("Load() error = %v, want a wrapped JSON type error for value %q", err, tt.wantValue)
			}
		})
	}
}

func TestDecodeJSONReportsNullAffineCoefficientPosition(t *testing.T) {
	input := `{"affine_params":[[1,0,0,0,1,0],[1,0,2,null,1,0]]}`
	want := "affine_params[1][3]"

	_, err := decodeJSON(strings.NewReader(input))

	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("decodeJSON() error = %v, want the coefficient position %q", err, want)
	}
}
