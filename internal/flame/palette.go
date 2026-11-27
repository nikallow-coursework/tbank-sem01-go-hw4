package flame

import (
	"errors"
	"fmt"
	"slices"
)

// Palette is an immutable gradient between ordered RGB stops.
type Palette struct {
	colors []RGB
}

// NewPalette validates and copies at least two RGB stops.
func NewPalette(colors []RGB) (*Palette, error) {
	if len(colors) < 2 {
		return nil, errors.New("palette requires at least two colors")
	}

	for i, color := range colors {
		if !color.IsValid() {
			return nil, fmt.Errorf("palette color %d: RGB components must be in [0, 1]", i)
		}
	}

	return &Palette{colors: slices.Clone(colors)}, nil
}

// Sample linearly interpolates the RGB stops at index in [0, 1].
// It returns RGB{} and false for an invalid index or a nil or zero-value palette.
func (p *Palette) Sample(index float64) (RGB, bool) {
	if p == nil || !isUnitInterval(index) || len(p.colors) < 2 {
		return RGB{}, false
	}

	last := len(p.colors) - 1
	position := index * float64(last)
	if position >= float64(last) {
		return p.colors[last], true
	}

	i := int(position) // Truncation is floor because position is nonnegative.
	fraction := position - float64(i)
	from, to := p.colors[i], p.colors[i+1]

	return RGB{
		R: from.R + (to.R-from.R)*fraction,
		G: from.G + (to.G-from.G)*fraction,
		B: from.B + (to.B-from.B)*fraction,
	}, true
}
