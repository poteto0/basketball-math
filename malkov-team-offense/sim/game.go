// Package sim plays a single team's offense through a game of possessions.
// There is no opponent: every possession starts from an entry state drawn from
// the team's start distribution, as in the chain model.
package sim

import (
	"math"
	"math/rand/v2"

	"github.com/poteto0/basketball-math/malkov-team-offense/model"
)

const (
	shotClock = 24.0
	orebClock = 14.0
	minHold   = 0.3
	periods   = 4
)

// entryTime is the time spent before the first touch of a chain.
var entryTime = [...]float64{model.Inbound: 7, model.Rebound: 4, model.Steal: 2.5}

// Event is one transition of the chain, logged at the moment it completes.
type Event struct {
	Game       int
	Period     int
	Time       float64 // elapsed offensive seconds
	Possession int     // possession id within the game
	Chain      int     // chain id within the game (an offensive rebound starts a new chain)
	From       model.State
	To         model.State
	Made       int    // successful attempts (shots, free throws)
	Attempts   int    // attempts (1 per shot, 2 per shooting foul)
	Note       string // "shotclock" for a shot clock violation
	Points     int
	Score      int // score after the event
}

// Game simulates Possessions possessions of one team. Emit, if non-nil,
// receives every event.
type Game struct {
	Team        *model.Team
	Rng         *rand.Rand
	ID          int
	Possessions int
	Emit        func(Event)

	score, chain, poss int
	t, clock           float64
}

// Result summarises a finished game.
type Result struct {
	Points, Chains int
}

// Play runs all possessions and returns the totals.
func (g *Game) Play() Result {
	for g.poss = 1; g.poss <= g.Possessions; g.poss++ {
		entry := model.Sample(g.Team.Start[:], g.Rng)
		g.clock = shotClock
		for g.chain++; g.playChain(entry); g.chain++ {
			entry, g.clock = model.Rebound, orebClock
		}
	}
	return Result{Points: g.score, Chains: g.chain - 1}
}

// playChain plays one chain and reports whether an offensive rebound continues
// the possession.
func (g *Game) playChain(entry model.State) bool {
	s := entry
	g.t += entryTime[entry]
	g.clock -= entryTime[entry]
	for {
		next := model.Sample(g.Team.P[s][:], g.Rng)
		if s.IsPlayer() {
			hold := math.Max(minHold, g.Rng.ExpFloat64()*g.Team.Players[s.Player()].Hold)
			if hold >= g.clock {
				g.t += g.clock
				g.emit(Event{From: s, To: model.Turnover, Note: "shotclock"})
				return false
			}
			g.t += hold
			g.clock -= hold
		}
		if next.IsOutcome() {
			return g.finish(s, next)
		}
		g.emit(Event{From: s, To: next})
		s = next
	}
}

// finish resolves outcome o reached from player state s.
func (g *Game) finish(s, o model.State) bool {
	n, pct, pts := g.Team.Players[s.Player()].Attempt(o)
	made, lastMade := 0, false
	for range n {
		lastMade = g.Rng.Float64() < pct
		if lastMade {
			made++
		}
	}
	g.emit(Event{From: s, To: o, Made: made, Attempts: n, Points: made * pts})
	return n > 0 && !lastMade && g.Rng.Float64() < g.Team.OReb
}

func (g *Game) emit(e Event) {
	g.score += e.Points
	if g.Emit != nil {
		e.Game, e.Time, e.Possession, e.Chain, e.Score = g.ID, g.t, g.poss, g.chain, g.score
		e.Period = (g.poss-1)*periods/g.Possessions + 1
		g.Emit(e)
	}
}
