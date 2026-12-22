package render

import "moodcover/internal/flame"

// cell stores the hit count and accumulated RGB components for one pixel.
type cell struct {
	hits             uint64
	red, green, blue float64
}

// histogram stores pixel accumulators in row-major order.
// It has a single owner during accumulation.
type histogram []cell

// add accumulates one hit and its color.
// The caller must provide a valid index and color and prevent hit count overflow.
func (h histogram) add(index int, rgb flame.RGB) {
	c := &h[index]

	c.hits++
	c.red += rgb.R
	c.green += rgb.G
	c.blue += rgb.B
}
