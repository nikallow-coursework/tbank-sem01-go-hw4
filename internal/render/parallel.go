package render

import "sync"

func workerIterations(iterations int64, workers, index int) int64 {
	count := iterations / int64(workers)
	if int64(index) < iterations%int64(workers) {
		count++
	}

	return count
}

func accumulate(iterations int64, seed uint64, p *prepared) histogram {
	if p.workers == 1 {
		return runChaos(iterations, p, newRandom(seed, 0))
	}

	results := make([]histogram, p.workers)

	var wg sync.WaitGroup
	for i := range results {
		count := workerIterations(iterations, p.workers, i)

		wg.Go(func() {
			results[i] = runChaos(count, p, newRandom(seed, uint64(i))) // #nosec G115 -- slice indices are nonnegative
		})
	}

	wg.Wait()

	h := results[0]
	for _, partial := range results[1:] {
		h.merge(partial)
	}

	return h
}
