// Package prob holds sampling and information-theory helpers for discrete distributions.
package prob

import (
	"math"
	"math/rand/v2"
)

// Sample draws an index from the probability row. Rounding slack goes to the
// last index with non-zero probability. It panics on an all-zero row.
func Sample(row []float64, rng *rand.Rand) int {
	u := rng.Float64()
	last := -1
	for i, p := range row {
		if p == 0 {
			continue
		}
		if u < p {
			return i
		}
		u -= p
		last = i
	}
	if last < 0 {
		panic("prob: empty distribution")
	}
	return last
}

// Entropy returns the Shannon entropy of p in bits.
func Entropy(p []float64) float64 {
	h := 0.0
	for _, x := range p {
		if x > 0 {
			h -= x * math.Log2(x)
		}
	}
	return h
}
