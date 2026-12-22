package render

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestNewRandomDerivation(t *testing.T) {
	tests := []struct {
		name          string
		workerIndex   uint64
		first, second uint64
	}{
		{name: "first worker", workerIndex: 0, first: 0xfe4ff9de03cefdae, second: 0x20ec7756e55921d4},
		{name: "second worker", workerIndex: 1, first: 0x0d003f0283b253c9, second: 0xf5557096c511543b},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := randomSequence(rand.New(rand.NewPCG(tt.first, tt.second)))

			got := randomSequence(newRandom(42, tt.workerIndex))

			if got != want {
				t.Errorf("worker %d sequence = %v, want %v", tt.workerIndex, got, want)
			}
		})
	}
}

func TestNewRandomReproducible(t *testing.T) {
	first, second := newRandom(0, 3), newRandom(0, 3)

	got, want := randomSequence(second), randomSequence(first)

	if got != want {
		t.Errorf("sequences for the same seed and worker index differ: %v and %v", got, want)
	}
}

func TestNewRandomUsesSeparateState(t *testing.T) {
	first, second := newRandom(42, 0), newRandom(42, 0)
	firstDraw := first.Float64()
	secondDraw := first.Float64()

	gotFirst := second.Float64()
	first.Float64()
	gotSecond := second.Float64()

	if gotFirst != firstDraw || gotSecond != secondDraw {
		t.Errorf("second RNG draws = (%g, %g), want (%g, %g) after advancing the first RNG", gotFirst, gotSecond, firstDraw, secondDraw)
	}
}

func TestNewRandomDistinctSequences(t *testing.T) {
	for _, tt := range []struct {
		name  string
		pairs [][2]uint64
	}{
		{name: "different seeds", pairs: [][2]uint64{{0, 0}, {1, 0}, {42, 0}, {math.MaxUint64, 0}}},
		{name: "different workers", pairs: [][2]uint64{{42, 0}, {42, 1}, {42, 2}, {42, math.MaxUint64}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			seen := make(map[[8]float64][2]uint64)

			for _, pair := range tt.pairs {
				got := randomSequence(newRandom(pair[0], pair[1]))

				if previous, ok := seen[got]; ok {
					t.Errorf("seed/index pairs %v and %v produced the same sequence %v", previous, pair, got)
				}
				seen[got] = pair
			}
		})
	}
}

func randomSequence(rng random) [8]float64 {
	var sequence [8]float64
	for i := range sequence {
		sequence[i] = rng.Float64()
	}

	return sequence
}
