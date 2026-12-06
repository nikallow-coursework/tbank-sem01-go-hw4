package config

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

const nullJSONOverrides = `{
	"width":null, "height":null, "threads":null, "symmetry":null,
	"iterations":null, "seed":null, "buffer_budget_bytes":null,
	"gamma":null, "viewport_half_extent":null, "output":null,
	"palette":null, "preset":null,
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

func TestDecodeJSONFunctionsValidation(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "null element",
			input: `{"functions":[{"name":"linear","weight":1},null]}`,
			want:  []string{"functions[1]"},
		},
		{
			name:  "missing name",
			input: `{"functions":[{"weight":1}]}`,
			want:  []string{"functions[0]", "name"},
		},
		{
			name:  "null name",
			input: `{"functions":[{"name":null,"weight":1}]}`,
			want:  []string{"functions[0]", "name"},
		},
		{
			name:  "missing weight",
			input: `{"functions":[{"name":"linear"}]}`,
			want:  []string{"functions[0]", "weight"},
		},
		{
			name:  "null weight",
			input: `{"functions":[{"name":"linear","weight":null}]}`,
			want:  []string{"functions[0]", "weight"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeJSON(strings.NewReader(tt.input))
			if err == nil {
				t.Fatalf("decodeJSON(%q) succeeded, want an error", tt.input)
			}

			for _, substr := range tt.want {
				if !strings.Contains(err.Error(), substr) {
					t.Errorf("decodeJSON(%q) error = %v, want substring %q", tt.input, err, substr)
				}
			}
		})
	}
}

func TestDecodeJSONFunctionsSemantics(t *testing.T) {
	t.Run("absent and null mean no override", func(t *testing.T) {
		for _, input := range []string{`{}`, `{"functions":null}`} {
			layer, err := decodeJSON(strings.NewReader(input))
			if err != nil {
				t.Fatalf("decodeJSON(%q): %v", input, err)
			}
			if layer.Functions != nil {
				t.Errorf("decodeJSON(%q).Functions = %#v, want nil", input, layer.Functions)
			}
		}
	})

	t.Run("empty array is explicit empty slice", func(t *testing.T) {
		layer, err := decodeJSON(strings.NewReader(`{"functions":[]}`))
		if err != nil {
			t.Fatalf("decodeJSON(): %v", err)
		}
		if layer.Functions == nil || len(layer.Functions) != 0 {
			t.Errorf("Functions = %#v, want non-nil empty slice", layer.Functions)
		}
	})

	t.Run("explicit zero values are preserved", func(t *testing.T) {
		layer, err := decodeJSON(strings.NewReader(`{"functions":[{"name":"","weight":0}]}`))
		if err != nil {
			t.Fatalf("decodeJSON(): %v", err)
		}
		want := []FunctionSpec{{Name: "", Weight: 0}}
		if !slices.Equal(layer.Functions, want) {
			t.Errorf("Functions = %+v, want %+v", layer.Functions, want)
		}
	})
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
