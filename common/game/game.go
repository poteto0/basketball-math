// Package game runs a fixed number of possessions of one offense against the
// shot clock, scores the outcomes and writes every transition to an
// event.Recorder. What happens on the court is delegated to an Offense model.
package game

import (
	"fmt"
	"math/rand/v2"

	"github.com/poteto0/basketball-math/common/event"
)

// State is a model state; its String is what the event log records.
type State interface {
	comparable
	fmt.Stringer
}

// Outcome says how a chain ending is scored: Attempts tries, each successful
// with probability Pct and worth Points. Attempts == 0 means a turnover.
type Outcome struct {
	Attempts int
	Pct      float64
	Points   int
}

// Offense is a team model the game can play.
type Offense[S State] interface {
	// Entry returns the state a chain starts in: a new possession, or the
	// continuation after an offensive rebound.
	Entry(rng *rand.Rand, oreb bool) S
	// Step returns the next state and the time spent in s before moving on.
	Step(s S, rng *rand.Rand) (next S, dt float64)
	// End reports whether moving from -> to ends the chain, and how it is scored.
	End(from, to S) (Outcome, bool)
	// ORebProb is the probability of an offensive rebound after a final miss.
	ORebProb() float64
}

// Learner is an optional Offense extension for models whose state depends on
// results: Result is called after every chain ending is resolved and before
// the event is recorded, with made out of attempts (0/0 for a turnover).
type Learner[S State] interface {
	Result(from, to S, made, attempts int)
}

// Rules are the clock rules of the game.
type Rules struct {
	ShotClock float64 // full shot clock
	ORebClock float64 // shot clock reset after an offensive rebound
	Periods   int     // possessions are split evenly into periods
}

// NBA are the default rules.
var NBA = Rules{ShotClock: 24, ORebClock: 14, Periods: 4}

// Game plays Possessions possessions of Offense. Recorder may be nil.
type Game[S State] struct {
	Team        string
	Offense     Offense[S]
	Rules       Rules
	Rng         *rand.Rand
	ID          int
	Possessions int
	Recorder    event.Recorder

	score, chain, poss int
	t, clock           float64
	err                error
}

// Result summarises a finished game.
type Result struct {
	Points, Chains int
}

// Play runs all possessions. It returns the first Recorder error, if any.
func (g *Game[S]) Play() (Result, error) {
	for g.poss = 1; g.poss <= g.Possessions && g.err == nil; g.poss++ {
		g.clock = g.Rules.ShotClock
		oreb := false
		for {
			g.chain++
			if !g.playChain(g.Offense.Entry(g.Rng, oreb)) {
				break
			}
			oreb, g.clock = true, g.Rules.ORebClock
		}
	}
	return Result{Points: g.score, Chains: g.chain}, g.err
}

// playChain plays one chain and reports whether an offensive rebound continues
// the possession.
func (g *Game[S]) playChain(s S) bool {
	for {
		next, dt := g.Offense.Step(s, g.Rng)
		if dt >= g.clock {
			g.t += g.clock
			if l, ok := g.Offense.(Learner[S]); ok {
				l.Result(s, s, 0, 0)
			}
			g.record(event.Event{From: s.String(), To: event.Turnover, Note: event.ShotClock})
			return false
		}
		g.t += dt
		g.clock -= dt
		if out, end := g.Offense.End(s, next); end {
			return g.finish(s, next, out)
		}
		g.record(event.Event{From: s.String(), To: next.String()})
		s = next
	}
}

func (g *Game[S]) finish(from, to S, out Outcome) bool {
	made, lastMade := 0, false
	for range out.Attempts {
		lastMade = g.Rng.Float64() < out.Pct
		if lastMade {
			made++
		}
	}
	if l, ok := g.Offense.(Learner[S]); ok {
		l.Result(from, to, made, out.Attempts)
	}
	g.record(event.Event{From: from.String(), To: to.String(), Made: made, Attempts: out.Attempts,
		Points: made * out.Points})
	return out.Attempts > 0 && !lastMade && g.Rng.Float64() < g.Offense.ORebProb()
}

func (g *Game[S]) record(e event.Event) {
	g.score += e.Points
	if g.Recorder == nil || g.err != nil {
		return
	}
	e.Team, e.Game, e.Time, e.Possession, e.Chain, e.Score = g.Team, g.ID, g.t, g.poss, g.chain, g.score
	e.Period = (g.poss-1)*g.Rules.Periods/g.Possessions + 1
	g.err = g.Recorder.Record(e)
}
