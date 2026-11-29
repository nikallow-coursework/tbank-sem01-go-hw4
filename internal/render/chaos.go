package render

import "moodcover/internal/flame"

// randomState initializes both coordinates in [-1, 1) and the color index in [0, 1).
func randomState(rng random) (flame.Point, float64) {
	return flame.Point{
		X: 2*rng.Float64() - 1,
		Y: 2*rng.Float64() - 1,
	}, rng.Float64()
}

// runChaos performs n transformation attempts using its own random stream and histogram.
// Invalid transformations reset the chain. The point and its rotated copies
// contribute independently when they fall inside the viewport.
func runChaos(n int64, p *prepared, rng random) histogram {
	h := make(histogram, p.pixels)
	point, colorIndex := randomState(rng)

	for range n {
		selected := selectTransformation(p.transformations, rng)

		next, ok := selected.transform.Apply(point)
		if !ok {
			point, colorIndex = randomState(rng)
			continue
		}

		point = next
		colorIndex = (colorIndex + selected.colorIndex) / 2

		// Both color indices are in [0, 1], so sampling the prepared palette cannot fail.
		rgb, _ := p.palette.Sample(colorIndex)

		if index, ok := p.viewport.index(point); ok {
			h.add(index, rgb)
		}

		for _, r := range p.rotations {
			rotated := r.apply(point)

			if index, ok := p.viewport.index(rotated); ok {
				h.add(index, rgb)
			}
		}
	}

	return h
}
