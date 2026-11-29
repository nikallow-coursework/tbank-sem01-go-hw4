package config

import (
	"reflect"
	"strings"
	"testing"
)

const nullJSONOverrides = `{
	"width":null, "height":null, "threads":null, "symmetry":null,
	"iterations":null, "seed":null, "buffer_budget_bytes":null,
	"gamma":null, "viewport_half_extent":null, "output":null,
	"functions":null, "affine_params":null
}`

func TestDecodeJSONAllFields(t *testing.T) {
	input := `{
		"width":640,
		"height":360,
		"threads":4,
		"symmetry":3,
		"iterations":5000000000,
		"seed":9223372036854775817,
		"buffer_budget_bytes":4294967296,
		"gamma":1.5,
		"viewport_half_extent":2.75,
		"output":"cover.png",
		"functions":[{"name":"swirl","weight":2.5},{"name":"linear","weight":0.25}],
		"affine_params":[[0.5,-2,3,4,-5,6],[7,8,0,-10,11,12]]
	}`
	want := Overrides{
		Width:              new(640),
		Height:             new(360),
		Threads:            new(4),
		Symmetry:           new(3),
		Iterations:         new(int64(5000000000)),
		Seed:               new(uint64(9223372036854775817)),
		BufferBudgetBytes:  new(uint64(4294967296)),
		Gamma:              new(1.5),
		ViewportHalfExtent: new(2.75),
		Output:             new("cover.png"),
		Functions:          []FunctionSpec{{Name: "swirl", Weight: 2.5}, {Name: "linear", Weight: 0.25}},
		AffineParams:       [][]float64{{0.5, -2, 3, 4, -5, 6}, {7, 8, 0, -10, 11, 12}},
	}

	got, err := decodeJSON(strings.NewReader(input))
	if err != nil {
		t.Fatalf("decodeJSON() error: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("decodeJSON() = %+v, want %+v", got, want)
	}
}

func TestDecodeJSONOptionalFields(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Overrides
	}{
		{name: "empty object", input: `{}`},
		{name: "missing fields", input: `{"width":640}`, want: Overrides{Width: new(640)}},
		{name: "null fields", input: nullJSONOverrides},
		{
			name: "explicit zero values",
			input: `{
				"width":0, "height":0, "threads":0, "symmetry":0,
				"iterations":0, "seed":0, "buffer_budget_bytes":0,
				"gamma":0, "viewport_half_extent":0, "output":""
			}`,
			want: Overrides{
				Width:              new(0),
				Height:             new(0),
				Threads:            new(0),
				Symmetry:           new(0),
				Iterations:         new(int64(0)),
				Seed:               new(uint64(0)),
				BufferBudgetBytes:  new(uint64(0)),
				Gamma:              new(0.0),
				ViewportHalfExtent: new(0.0),
				Output:             new(""),
			},
		},
		{
			name:  "explicit empty arrays",
			input: `{"functions":[],"affine_params":[]}`,
			want:  Overrides{Functions: []FunctionSpec{}, AffineParams: [][]float64{}},
		},
		{
			name:  "trailing whitespace",
			input: "{\"threads\":2} \t\r\n",
			want:  Overrides{Threads: new(2)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeJSON(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("decodeJSON() error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("decodeJSON() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDecodeJSONRejectsInvalidDocuments(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "malformed object", input: `{"width":640,}`},
		{name: "unfinished object", input: `{"width":640`},
		{name: "null root", input: "null"},
		{name: "array root", input: "[]"},
		{name: "string root", input: `"config"`},
		{name: "number root", input: "42"},
		{name: "boolean root", input: "true"},
		{name: "second object", input: "{} {}"},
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

func TestDecodeJSONRejectsInvalidFields(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "unknown top-level field", input: `{"threads":2,"extra":1}`},
		{name: "unknown function field", input: `{"functions":[{"name":"linear","weight":1,"extra":1}]}`},
		{name: "object instead of functions array", input: `{"functions":{"name":"linear","weight":1}}`},
		{name: "string function weight", input: `{"functions":[{"name":"linear","weight":"1"}]}`},
		{name: "object instead of affine array", input: `{"affine_params":{}}`},
		{name: "fractional threads", input: `{"threads":2.5}`},
		{name: "negative seed", input: `{"seed":-1}`},
		{name: "negative buffer budget", input: `{"buffer_budget_bytes":-1}`},
		{name: "int overflow", input: `{"width":9223372036854775808}`},
		{name: "int64 overflow", input: `{"iterations":9223372036854775808}`},
		{name: "uint64 overflow", input: `{"seed":18446744073709551616}`},
		{name: "float64 overflow", input: `{"gamma":1e309}`},
		{name: "string affine coefficient", input: `{"affine_params":[[1,"0",0,0,1,0]]}`},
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

func TestDecodeJSONReportsNullAffineCoefficientPosition(t *testing.T) {
	input := `{"affine_params":[[1,0,0,0,1,0],[1,0,2,null,1,0]]}`
	want := "affine_params[1][3]"

	_, err := decodeJSON(strings.NewReader(input))

	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("decodeJSON() error = %v, want the coefficient position %q", err, want)
	}
}
