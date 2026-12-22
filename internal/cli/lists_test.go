package cli

import (
	"math"
	"moodcover/internal/config"
	"slices"
	"strings"
	"testing"
)

func TestParseFunctions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []config.FunctionSpec
	}{
		{name: "one function", input: "linear:1", want: []config.FunctionSpec{{Name: "linear", Weight: 1}}},
		{
			name:  "ordered functions with fractional weights and spaces",
			input: " swirl : 0.5 , horseshoe : 1.25 , linear : 2 ",
			want: []config.FunctionSpec{
				{Name: "swirl", Weight: 0.5},
				{Name: "horseshoe", Weight: 1.25},
				{Name: "linear", Weight: 2},
			},
		},
		{name: "explicit empty list", input: "", want: []config.FunctionSpec{}},
		{
			name:  "values for downstream validation",
			input: "unknown:1,linear:-0.5,swirl:NaN",
			want: []config.FunctionSpec{
				{Name: "unknown", Weight: 1},
				{Name: "linear", Weight: -0.5},
				{Name: "swirl", Weight: math.NaN()},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseFunctions(tt.input)
			if err != nil {
				t.Fatalf("parseFunctions(%q) error: %v", tt.input, err)
			}

			equal := slices.EqualFunc(got, tt.want, func(a, b config.FunctionSpec) bool {
				return a.Name == b.Name && (a.Weight == b.Weight || (math.IsNaN(a.Weight) && math.IsNaN(b.Weight)))
			})
			if got == nil || !equal {
				t.Errorf("parseFunctions(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseFunctionsRejectsMalformedEntries(t *testing.T) {
	tests := []struct {
		name  string
		input string
		index string
	}{
		{"missing separator", "linear", "functions[0]"},
		{"empty name", " :1", "functions[0]"},
		{"empty weight", "linear: ", "functions[0]"},
		{"invalid weight in third entry", "linear:1,swirl:2,polar:bad", "functions[2]"},
		{"empty middle entry", "linear:1,,swirl:2", "functions[1]"},
		{"trailing comma", "linear:1,", "functions[1]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseFunctions(tt.input)

			if err == nil || !strings.Contains(err.Error(), tt.index) {
				t.Errorf("parseFunctions(%q) error = %v, want location %s", tt.input, err, tt.index)
			}
		})
	}
}

func TestParseAffineParams(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  [][]float64
	}{
		{name: "one row", input: "1,0,0,0,1,0", want: [][]float64{{1, 0, 0, 0, 1, 0}}},
		{
			name:  "ordered rows with spaces, zeroes and signed fractions",
			input: " 1 , 0 , -0.5 , 2 , -3 , 0.25 ; -4 , 5 , 6 , 7 , 8 , 9 ",
			want:  [][]float64{{1, 0, -0.5, 2, -3, 0.25}, {-4, 5, 6, 7, 8, 9}},
		},
		{name: "explicit empty list", input: "", want: [][]float64{}},
		{
			name:  "five and seven coefficients are preserved",
			input: "1,2,3,4,5;6,7,8,9,10,11,12",
			want:  [][]float64{{1, 2, 3, 4, 5}, {6, 7, 8, 9, 10, 11, 12}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAffineParams(tt.input)
			if err != nil {
				t.Fatalf("parseAffineParams(%q) error: %v", tt.input, err)
			}

			if got == nil || !slices.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("parseAffineParams(%q) = %#v, want %#v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseAffineParamsRejectsMalformedCoefficients(t *testing.T) {
	tests := []struct {
		name  string
		input string
		index string
	}{
		{"invalid coefficient in second row", "1,0,0,0,1,0;1,0,bad,0,1,0", "affine-params[1][2]"},
		{"empty coefficient", "1, ,0,0,1,0", "affine-params[0][1]"},
		{"empty middle row", "1,0,0,0,1,0; ;1,0,0,0,1,0", "affine-params[1][0]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseAffineParams(tt.input)

			if err == nil || !strings.Contains(err.Error(), tt.index) {
				t.Errorf("parseAffineParams(%q) error = %v, want location %s", tt.input, err, tt.index)
			}
		})
	}
}
