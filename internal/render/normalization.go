package render

import (
	"errors"
	"fmt"
	"image"
	"math"
)

// normalize converts accumulated hits and RGB sums to an opaque RGBA image.
// It uses logarithmic density and applies gamma to brightness,
// preserving color ratios before quantization. The histogram is left unchanged.
func normalize(h histogram, w, hgt int, gamma float64) (*image.RGBA, error) {
	if w <= 0 || hgt <= 0 {
		return nil, errors.New("image dimensions must be positive")
	}
	if w > math.MaxInt/hgt {
		return nil, errors.New("image pixel count overflows int")
	}
	if pixels := w * hgt; len(h) != pixels {
		return nil, fmt.Errorf("histogram has %d cells for %d pixels", len(h), pixels)
	}
	if gamma <= 0 || math.IsNaN(gamma) || math.IsInf(gamma, 0) {
		return nil, errors.New("gamma must be finite and positive")
	}

	var maxHits uint64
	for _, c := range h {
		maxHits = max(maxHits, c.hits)
	}
	if maxHits == 0 {
		return nil, errors.New("empty image: histogram has no hits")
	}

	img := image.NewRGBA(image.Rect(0, 0, w, hgt))
	maxDensity := math.Log1p(float64(maxHits))
	inverseGamma := 1 / gamma
	visible := false

	for i, c := range h {
		offset := rgbaPixelBytes * i
		img.Pix[offset+3] = 255

		if c.hits == 0 {
			continue
		}

		hits := float64(c.hits)

		// Maximum density remains fully bright, even for extremely small gamma values.
		brightness := 1.0
		if c.hits != maxHits {
			brightness = math.Log1p(hits) / maxDensity
			if gamma != 1 && brightness < 1 {
				brightness = math.Pow(brightness, inverseGamma)
			}
		}

		r := quantize((c.red / hits) * brightness)
		g := quantize((c.green / hits) * brightness)
		b := quantize((c.blue / hits) * brightness)

		img.Pix[offset], img.Pix[offset+1], img.Pix[offset+2] = r, g, b
		visible = visible || r != 0 || g != 0 || b != 0
	}

	if !visible {
		return nil, errors.New("empty image: all pixels are black after quantization")
	}

	return img, nil
}

// quantize clamps a normalized color component and rounds it to eight bits.
func quantize(component float64) uint8 {
	return uint8(math.Round(min(max(component, 0), 1) * 255))
}
