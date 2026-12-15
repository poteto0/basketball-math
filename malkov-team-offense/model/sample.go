package model

import "math/rand/v2"

// Sample draws a state from the probability row. Rounding slack goes to the last
// state with non-zero probability.
func Sample(row []float64, rng *rand.Rand) State {
	u := rng.Float64()
	last := State(-1)
	for s, p := range row {
		if p == 0 {
			continue
		}
		if u < p {
			return State(s)
		}
		u -= p
		last = State(s)
	}
	if last < 0 {
		panic("empty transition row")
	}
	return last
}
