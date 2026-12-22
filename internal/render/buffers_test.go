package render

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

func TestHistogramCellSize(t *testing.T) {
	if got := unsafe.Sizeof(cell{}); got != histogramCellBytes {
		t.Errorf("cell occupies %d bytes, budget counts %d", got, histogramCellBytes)
	}
}

func TestRotationSize(t *testing.T) {
	if got := unsafe.Sizeof(rotation{}); got != rotationBytes {
		t.Errorf("rotation occupies %d bytes, budget counts %d", got, rotationBytes)
	}
}

func TestCheckBuffersBudget(t *testing.T) {
	tests := []struct {
		name               string
		width, height      int
		iterations         int64
		threads, symmetry  int
		wantPixels, active int
		bytes              uint64
	}{
		{name: "single pixel", width: 1, height: 1, iterations: 1, threads: 1, symmetry: 1, wantPixels: 1, active: 1, bytes: 36},
		{name: "single pixel with rotations", width: 1, height: 1, iterations: 1, threads: 1, symmetry: 4, wantPixels: 1, active: 1, bytes: 84},
		{name: "one histogram", width: 2, height: 2, iterations: 10, threads: 1, symmetry: 1, wantPixels: 4, active: 1, bytes: 144},
		{name: "two histograms", width: 2, height: 2, iterations: 10, threads: 2, symmetry: 1, wantPixels: 4, active: 2, bytes: 272},
		{name: "shared rotations", width: 2, height: 2, iterations: 10, threads: 2, symmetry: 4, wantPixels: 4, active: 2, bytes: 320},
		{name: "inactive workers", width: 2, height: 2, iterations: 2, threads: 8, symmetry: 1, wantPixels: 4, active: 2, bytes: 272},
		{name: "rectangular image", width: 6, height: 4, iterations: 100, threads: 1, symmetry: 1, wantPixels: 24, active: 1, bytes: 864},
		{name: "large iteration count", width: 1, height: 1, iterations: math.MaxInt64, threads: 2, symmetry: 1, wantPixels: 1, active: 2, bytes: 68},
		{
			name:       "maximum hit count",
			width:      1,
			height:     1,
			iterations: math.MaxUint64 / 3,
			threads:    1,
			symmetry:   3,
			wantPixels: 1,
			active:     1,
			bytes:      68,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				Width: tt.width, Height: tt.height, Iterations: tt.iterations,
				Threads: tt.threads, Symmetry: tt.symmetry,
			}

			cfg.BufferBudgetBytes = tt.bytes

			pixels, active, err := checkBuffers(cfg)

			if pixels != tt.wantPixels || active != tt.active || err != nil {
				t.Errorf("checkBuffers(budget=%d) = (%d, %d, %v), want (%d, %d, nil)",
					cfg.BufferBudgetBytes, pixels, active, err, tt.wantPixels, tt.active)
			}

			cfg.BufferBudgetBytes = tt.bytes - 1

			pixels, active, err = checkBuffers(cfg)

			required := strconv.FormatUint(tt.bytes, 10) + " bytes"
			allowed := "budget of " + strconv.FormatUint(cfg.BufferBudgetBytes, 10) + " bytes"
			if pixels != 0 || active != 0 || err == nil ||
				!strings.Contains(err.Error(), required) || !strings.Contains(err.Error(), allowed) {
				t.Errorf("checkBuffers(budget=%d) = (%d, %d, %v), want (0, 0, budget error requiring %d bytes)",
					cfg.BufferBudgetBytes, pixels, active, err, tt.bytes)
			}
		})
	}
}

func TestCheckBuffersRejectsNonpositiveParameters(t *testing.T) {
	base := Config{Width: 1, Height: 1, Iterations: 1, Threads: 1, Symmetry: 1, BufferBudgetBytes: 36}
	tests := []struct {
		name   string
		change func(*Config)
		want   string
	}{
		{name: "zero width", change: func(c *Config) { c.Width = 0 }, want: "dimensions"},
		{name: "negative width", change: func(c *Config) { c.Width = -1 }, want: "dimensions"},
		{name: "zero height", change: func(c *Config) { c.Height = 0 }, want: "dimensions"},
		{name: "negative height", change: func(c *Config) { c.Height = -1 }, want: "dimensions"},
		{name: "zero iterations", change: func(c *Config) { c.Iterations = 0 }, want: "iterations"},
		{name: "negative iterations", change: func(c *Config) { c.Iterations = -1 }, want: "iterations"},
		{name: "zero threads", change: func(c *Config) { c.Threads = 0 }, want: "threads"},
		{name: "negative threads", change: func(c *Config) { c.Threads = -1 }, want: "threads"},
		{name: "zero symmetry", change: func(c *Config) { c.Symmetry = 0 }, want: "symmetry"},
		{name: "negative symmetry", change: func(c *Config) { c.Symmetry = -1 }, want: "symmetry"},
		{name: "zero budget", change: func(c *Config) { c.BufferBudgetBytes = 0 }, want: "budget"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := base
			tt.change(&cfg)

			pixels, active, err := checkBuffers(cfg)

			if pixels != 0 || active != 0 || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("checkBuffers() = (%d, %d, %v), want (0, 0, error containing %q)", pixels, active, err, tt.want)
			}
		})
	}
}

func TestCheckBuffersRejectsOverflow(t *testing.T) {
	resultLimit := math.MaxInt/int(unsafe.Sizeof(histogram(nil))) + 1
	tests := []struct {
		name              string
		width, height     int
		iterations        int64
		threads, symmetry int
		require64BitInt   bool
		want              string
	}{
		{
			name: "pixel count", width: math.MaxInt, height: 2, iterations: 1, threads: 1, symmetry: 1,
			want: "pixel count overflows",
		},
		{
			name: "histogram bytes", width: math.MaxInt/32 + 1, height: 1, iterations: 1, threads: 1, symmetry: 1,
			want: "histogram buffer size overflows int",
		},
		{
			name: "rotation bytes", width: 1, height: 1, iterations: 1, threads: 1, symmetry: math.MaxInt/16 + 2,
			want: "rotation buffer size overflows",
		},
		{
			name: "maximum hits", width: 1, height: 1, iterations: math.MaxUint64/3 + 1, threads: 1, symmetry: 3,
			want: "hit count overflows",
		},
		{
			name: "worker results", width: 1, height: 1, iterations: int64(resultLimit), threads: resultLimit, symmetry: 1,
			want: "worker results size overflows",
		},
		{
			name: "combined histogram bytes", width: math.MaxInt / 32, height: 1, iterations: 3, threads: 3, symmetry: 1,
			require64BitInt: true, want: "combined histogram buffer size overflows uint64",
		},
		{
			name: "total bytes", width: math.MaxInt / 32, height: 1, iterations: 2, threads: 2, symmetry: 1,
			require64BitInt: true, want: "total render buffer size overflows uint64",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.require64BitInt && strconv.IntSize != 64 {
				t.Skip("the byte count in this case overflows uint64 only with 64-bit int")
			}

			cfg := Config{
				Width: tt.width, Height: tt.height, Iterations: tt.iterations,
				Threads: tt.threads, Symmetry: tt.symmetry, BufferBudgetBytes: math.MaxUint64,
			}

			pixels, active, err := checkBuffers(cfg)

			if pixels != 0 || active != 0 || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("checkBuffers() = (%d, %d, %v), want (0, 0, error containing %q)", pixels, active, err, tt.want)
			}
		})
	}
}

func TestCheckBuffersAcceptsRepresentableLimits(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
	}{
		{
			name: "largest histogram",
			cfg: Config{
				Width: math.MaxInt / 32, Height: 1, Iterations: 1, Threads: 1, Symmetry: 1,
				BufferBudgetBytes: (math.MaxInt / 32) * 36,
			},
		},
		{
			name: "largest rotation buffer",
			cfg: Config{
				Width: 1, Height: 1, Iterations: 1, Threads: 1, Symmetry: math.MaxInt/16 + 1,
				BufferBudgetBytes: 36 + (math.MaxInt/16)*16,
			},
		},
		{
			name: "combined histograms larger than max int",
			cfg: Config{
				Width: math.MaxInt / 64, Height: 1, Iterations: 3, Threads: 3, Symmetry: 1,
				BufferBudgetBytes: (math.MaxInt / 64) * 100,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pixels, active, err := checkBuffers(tt.cfg)

			if pixels != tt.cfg.Width || active != tt.cfg.Threads || err != nil {
				t.Errorf("checkBuffers() = (%d, %d, %v), want (%d, %d, nil)",
					pixels, active, err, tt.cfg.Width, tt.cfg.Threads)
			}
		})
	}
}
