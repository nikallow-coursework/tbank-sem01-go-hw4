package flame

import (
	"math"
	"testing"
)

func TestRGBIsValid(t *testing.T) {
	tests := []struct {
		name  string
		color RGB
		want  bool
	}{
		{name: "zero value is black", color: RGB{}, want: true},
		{name: "white", color: RGB{R: 1, G: 1, B: 1}, want: true},
		{name: "fractional components", color: RGB{R: 0.2, G: 0.5, B: 0.8}, want: true},
		{name: "red below zero", color: RGB{R: -0.1, G: 0.5, B: 0.5}, want: false},
		{name: "green above one", color: RGB{R: 0.5, G: 1.1, B: 0.5}, want: false},
		{name: "NaN in blue", color: RGB{R: 0.5, G: 0.5, B: math.NaN()}, want: false},
		{name: "positive infinity in red", color: RGB{R: math.Inf(1), G: 0.5, B: 0.5}, want: false},
		{name: "negative infinity in green", color: RGB{R: 0.5, G: math.Inf(-1), B: 0.5}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.color.IsValid()

			if got != tt.want {
				t.Errorf("RGB%+v.IsValid() = %t, want %t", tt.color, got, tt.want)
			}
		})
	}
}
