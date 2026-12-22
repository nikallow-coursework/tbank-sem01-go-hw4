package render

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
)

// random supplies values in [0, 1) to the rendering algorithm.
type random interface {
	Float64() float64
}

// newRandom creates a separately owned generator reproducibly seeded by seed and workerIndex.
func newRandom(seed, workerIndex uint64) *rand.Rand {
	var input [16]byte

	binary.LittleEndian.PutUint64(input[:8], seed)
	binary.LittleEndian.PutUint64(input[8:], workerIndex)

	digest := sha256.Sum256(input[:])
	seed1 := binary.LittleEndian.Uint64(digest[:8])
	seed2 := binary.LittleEndian.Uint64(digest[8:16])

	return rand.New(rand.NewPCG(seed1, seed2))
}
