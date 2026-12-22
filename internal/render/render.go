package render

import "image"

// Render validates cfg and generates a fractal flame image.
// Equal configurations, seeds and worker counts produce equal pixel buffers within the same execution environment.
func Render(cfg Config) (*image.RGBA, error) {
	p, err := prepare(cfg)
	if err != nil {
		return nil, err
	}

	h := accumulate(cfg.Iterations, cfg.Seed, p)

	return normalize(h, cfg.Width, cfg.Height, cfg.Gamma)
}
