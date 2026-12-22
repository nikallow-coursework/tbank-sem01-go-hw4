package render

import "image"

// Render validates cfg and generates a fractal flame image.
// Equal configurations and seeds produce equal pixel buffers for the supported
// single-threaded mode within the same execution environment.
func Render(cfg Config) (*image.RGBA, error) {
	p, err := prepare(cfg)
	if err != nil {
		return nil, err
	}

	h := runChaos(cfg.Iterations, p, newRandom(cfg.Seed, 0))

	return normalize(h, cfg.Width, cfg.Height, cfg.Gamma)
}
