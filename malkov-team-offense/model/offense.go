package model

import (
	"math"
	"math/rand/v2"

	"github.com/poteto0/basketball-math/common/game"
	"github.com/poteto0/basketball-math/common/prob"
)

// Time model of the chain: entries take a fixed time before the first touch,
// players hold the ball for max(minHold, Exp(mean = Player.Hold)) seconds.
var entryTime = [...]float64{Inbound: 7, Rebound: 4, Steal: 2.5}

const minHold = 0.3

var _ game.Offense[State] = (*Team)(nil)

// Sample draws a state from a probability row.
func Sample(row []float64, rng *rand.Rand) State { return State(prob.Sample(row, rng)) }

// Entry starts a new possession from the start distribution, or a rebound chain.
func (t *Team) Entry(rng *rand.Rand, oreb bool) State {
	if oreb {
		return Rebound
	}
	return Sample(t.Start[:], rng)
}

// Step draws the next state from P and the time spent in s.
func (t *Team) Step(s State, rng *rand.Rand) (State, float64) {
	next := Sample(t.P[s][:], rng)
	if s.IsEntry() {
		return next, entryTime[s]
	}
	return next, math.Max(minHold, rng.ExpFloat64()*t.Players[s.Player()].Hold)
}

// End reports whether to is an outcome and how player from scores it.
func (t *Team) End(from, to State) (game.Outcome, bool) {
	if !to.IsOutcome() {
		return game.Outcome{}, false
	}
	n, pct, pts := t.Players[from.Player()].Attempt(to)
	return game.Outcome{Attempts: n, Pct: pct, Points: pts}, true
}

// ORebProb is the offensive rebound probability after a final miss.
func (t *Team) ORebProb() float64 { return t.OReb }
