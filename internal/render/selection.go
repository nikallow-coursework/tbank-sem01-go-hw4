package render

import (
	"math"
	"sort"
)

// selectTransformation samples a nonempty list with finite, strictly increasing cumulative weights.
func selectTransformation(transformations []preparedTransformation, rng random) preparedTransformation {
	total := transformations[len(transformations)-1].cumulativeWeight
	target := rng.Float64() * total
	if target == total {
		target = math.Nextafter(total, 0)
	}

	index := sort.Search(len(transformations), func(i int) bool {
		return transformations[i].cumulativeWeight > target
	})

	return transformations[index]
}
