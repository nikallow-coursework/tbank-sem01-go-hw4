package render

import (
	"errors"
	"fmt"
	"math"
	"unsafe"
)

const (
	histogramCellBytes = 32
	rgbaPixelBytes     = 4
	rotationBytes      = 16
)

// checkBuffers validates allocation sizes and the configured buffer budget.
// It returns the pixel count and the number of workers with nonzero workloads.
// The budget covers histogram, RGBA and rotation payloads, not total process memory.
func checkBuffers(cfg Config) (pixels, active int, err error) {
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, errors.New("render dimensions must be positive")
	}
	if cfg.Iterations <= 0 {
		return 0, 0, errors.New("render iterations must be positive")
	}
	if cfg.Threads <= 0 {
		return 0, 0, errors.New("render threads must be positive")
	}
	if cfg.Symmetry <= 0 {
		return 0, 0, errors.New("render symmetry must be positive")
	}
	if cfg.BufferBudgetBytes == 0 {
		return 0, 0, errors.New("render buffer budget must be positive")
	}

	if cfg.Width > math.MaxInt/cfg.Height {
		return 0, 0, errors.New("render pixel count overflows int")
	}
	pixelCount := uint64(cfg.Width) * uint64(cfg.Height)

	if pixelCount > math.MaxInt/histogramCellBytes {
		return 0, 0, errors.New("histogram buffer size overflows int")
	}

	rotations := cfg.Symmetry - 1
	if rotations > math.MaxInt/rotationBytes {
		return 0, 0, errors.New("rotation buffer size overflows int")
	}

	// Every iteration can contribute up to Symmetry hits, possibly to the same pixel.
	if uint64(cfg.Iterations) > math.MaxUint64/uint64(cfg.Symmetry) {
		return 0, 0, errors.New("maximum hit count overflows uint64")
	}

	active = int(min(cfg.Iterations, int64(cfg.Threads)))

	// Worker result headers must fit in int but are not included in the payload budget.
	const resultBytes = int(unsafe.Sizeof(histogram(nil)))
	if active < 0 || active > math.MaxInt/resultBytes {
		return 0, 0, errors.New("worker results size overflows int")
	}

	workers := uint64(active)
	oneHistogramBytes := pixelCount * histogramCellBytes
	if workers > math.MaxUint64/oneHistogramBytes {
		return 0, 0, errors.New("combined histogram buffer size overflows uint64")
	}
	allHistogramBytes := oneHistogramBytes * workers

	// RGBA is smaller than a histogram with the same dimensions.
	// Both shared buffers fit individually in int, so their sum fits in uint64.
	sharedBytes := pixelCount*rgbaPixelBytes + uint64(rotations)*rotationBytes
	if allHistogramBytes > math.MaxUint64-sharedBytes {
		return 0, 0, errors.New("total render buffer size overflows uint64")
	}
	totalBytes := allHistogramBytes + sharedBytes

	if totalBytes > cfg.BufferBudgetBytes {
		return 0, 0, fmt.Errorf(
			"render buffers require %d bytes, exceeding budget of %d bytes",
			totalBytes,
			cfg.BufferBudgetBytes,
		)
	}

	return int(pixelCount), active, nil
}
