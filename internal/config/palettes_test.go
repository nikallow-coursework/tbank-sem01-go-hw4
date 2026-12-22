package config

import (
	"moodcover/internal/flame"
	"slices"
	"testing"
)

func TestPaletteNames(t *testing.T) {
	want := []string{"cold", "mono", "neon", "pastel", "warm"}

	if got := PaletteNames(); !slices.Equal(got, want) {
		t.Errorf("PaletteNames() = %v, want %v", got, want)
	}
}

func TestPaletteByName(t *testing.T) {
	for _, name := range PaletteNames() {
		t.Run(name, func(t *testing.T) {
			colors, err := paletteByName(name)
			if err != nil {
				t.Fatalf("paletteByName(%q): %v", name, err)
			}

			if _, err := flame.NewPalette(colors); err != nil {
				t.Fatalf("invalid color stops: %v", err)
			}

			if name == "mono" {
				for i, color := range colors {
					if color.R != color.G || color.G != color.B {
						t.Errorf("color stop %d = %+v, want equal RGB components", i, color)
					}
				}
			}
		})
	}
}

func TestPaletteByNameReturnsIndependentSlices(t *testing.T) {
	first, err := paletteByName("warm")
	if err != nil {
		t.Fatalf("first paletteByName(): %v", err)
	}
	second, err := paletteByName("warm")
	if err != nil {
		t.Fatalf("second paletteByName(): %v", err)
	}

	want := second[0]
	first[0] = flame.RGB{R: 0, G: 0, B: 0}

	if second[0] != want {
		t.Errorf("mutating first palette affected second: got %+v, want %+v", second[0], want)
	}
}
