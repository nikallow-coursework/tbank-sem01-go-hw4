package config

import (
	"moodcover/internal/flame"
	"testing"
)

func TestPaletteByName(t *testing.T) {
	for _, name := range []string{"warm", "cold", "neon", "pastel", "mono"} {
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
