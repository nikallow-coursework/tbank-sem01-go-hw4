package render

import (
	"moodcover/internal/flame"
	"slices"
	"testing"
)

func TestWorkerIterations(t *testing.T) {
	tests := []struct {
		iterations int64
		workers    int
		want       []int64
	}{
		{iterations: 10, workers: 1, want: []int64{10}},
		{iterations: 12, workers: 4, want: []int64{3, 3, 3, 3}},
		{iterations: 10, workers: 4, want: []int64{3, 3, 2, 2}},
		{iterations: 5, workers: 3, want: []int64{2, 2, 1}},
		{iterations: 3, workers: 3, want: []int64{1, 1, 1}},
	}

	for _, tt := range tests {
		for i, want := range tt.want {
			if got := workerIterations(tt.iterations, tt.workers, i); got != want {
				t.Errorf(
					"workerIterations(%d, %d, %d) = %d, want %d",
					tt.iterations, tt.workers, i, got, want,
				)
			}
		}
	}
}

func TestAccumulate(t *testing.T) {
	for _, threads := range []int{1, 2, 4, 8, 20} {
		for _, symmetry := range []int{1, 4} {
			cfg := validConfig()
			cfg.Iterations, cfg.Threads, cfg.Symmetry = 11, threads, symmetry
			cfg.Transformations[0].Affine = flame.Affine{}
			p := requirePrepared(t, cfg)

			got := accumulate(cfg.Iterations, cfg.Seed, p)
			var hits uint64
			for _, c := range got {
				hits += c.hits
			}
			if hits != 11*uint64(symmetry) { // #nosec G115 -- test symmetry values are positive
				t.Errorf("threads %d symmetry %d: hits = %d", threads, symmetry, hits)
			}
			if p.workers != min(threads, int(cfg.Iterations)) {
				t.Errorf("active workers = %d", p.workers)
			}

			want := runChaos(workerIterations(cfg.Iterations, p.workers, 0), p, newRandom(cfg.Seed, 0))
			for i := 1; i < p.workers; i++ {
				want.merge(runChaos(workerIterations(cfg.Iterations, p.workers, i), p, newRandom(cfg.Seed, uint64(i))))
			}
			if !slices.Equal(got, want) {
				t.Errorf("threads %d symmetry %d: histogram differs from sequential reference", threads, symmetry)
			}
		}
	}
}

func TestAccumulateSequentialReference(t *testing.T) {
	cfg := validConfig()
	cfg.Iterations, cfg.Threads = 101, 4
	cfg.Transformations = []TransformationSpec{
		{Name: "linear", Weight: 1, Affine: flame.Affine{A: 0.5, E: 0.5, C: 0.3}},
		{Name: "linear", Weight: 2, Affine: flame.Affine{A: 0.5, E: 0.5, F: -0.3}},
	}
	p := requirePrepared(t, cfg)

	got := accumulate(cfg.Iterations, cfg.Seed, p)
	want := runChaos(workerIterations(cfg.Iterations, p.workers, 0), p, newRandom(cfg.Seed, 0))
	for i := 1; i < p.workers; i++ {
		want.merge(runChaos(workerIterations(cfg.Iterations, p.workers, i), p, newRandom(cfg.Seed, uint64(i)))) // #nosec G115 -- index is positive
	}

	if !slices.Equal(got, want) {
		t.Error("parallel histogram differs from sequential reference")
	}
}
