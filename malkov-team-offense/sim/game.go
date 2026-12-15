// Package sim plays full games between two Markov offenses.
package sim

import (
	"math"
	"math/rand/v2"

	"github.com/poteto0/basketball-math/malkov-team-offense/model"
)

const (
	periodLen   = 720.0 // 12 min
	overtimeLen = 300.0
	shotClock   = 24.0
	orebClock   = 14.0
	minHold     = 0.3
)

// entryTime is the time spent before the first touch of a chain.
var entryTime = [...]float64{model.Inbound: 7, model.Rebound: 4, model.Steal: 2.5}

// Event is one transition of the chain, logged at the moment it completes.
type Event struct {
	Game     int
	Period   int
	Time     float64 // elapsed game seconds
	Team     int     // 0 = home, 1 = away (offense)
	Chain    int     // chain id within the game
	From     model.State
	To       model.State
	Made     int    // successful attempts (shots, free throws)
	Attempts int    // attempts (1 per shot, 2 per shooting foul)
	Note     string // "shotclock" for a shot clock violation
	Points   int
	Score    [2]int // score after the event
}

// Game simulates one game. Emit, if non-nil, receives every event.
type Game struct {
	Teams [2]*model.Team
	Rng   *rand.Rand
	ID    int
	Emit  func(Event)

	score  [2]int
	t      float64
	clock  float64 // shot clock
	period int
	chain  int
	chains [2]int // number of chains per team
}

// Result summarises a finished game.
type Result struct {
	Score  [2]int
	Chains [2]int
}

// Play runs the game until a period ends with a decided score.
func (g *Game) Play() Result {
	end := 0.0
	for {
		g.period++
		if g.period <= 4 {
			end += periodLen
		} else {
			end += overtimeLen
		}
		off, entry := (g.period+1)%2, model.Inbound // alternate the opening inbound
		g.clock = shotClock
		for g.t < end {
			off, entry = g.possession(off, entry, end)
		}
		if g.period >= 4 && g.score[0] != g.score[1] {
			return Result{Score: g.score, Chains: g.chains}
		}
	}
}

// possession plays one chain and returns who has the ball next and how.
// A chain cut by the end of the period is left without an outcome.
func (g *Game) possession(off int, entry model.State, end float64) (int, model.State) {
	team := g.Teams[off]
	g.chain++
	g.chains[off]++
	s := entry
	g.advance(entryTime[entry])
	for g.t < end {
		next := model.Sample(team.P[s][:], g.Rng)
		if s.IsPlayer() {
			hold := math.Max(minHold, g.Rng.ExpFloat64()*team.Players[s.Player()].Hold)
			if hold >= g.clock && g.t+g.clock < end {
				g.advance(g.clock)
				g.emit(Event{Team: off, From: s, To: model.Turnover, Note: "shotclock"})
				return g.turnover(off, model.Steal)
			}
			g.advance(hold)
			if g.t >= end {
				break
			}
		}
		if next.IsOutcome() {
			return g.finish(off, s, next)
		}
		g.emit(Event{Team: off, From: s, To: next})
		s = next
	}
	g.t = end
	return off, model.Inbound
}

// finish resolves outcome o reached from player state s.
func (g *Game) finish(off int, s, o model.State) (int, model.State) {
	if o == model.Turnover {
		g.emit(Event{Team: off, From: s, To: o})
		return g.turnover(off, model.Steal)
	}
	n, pct, pts := g.Teams[off].Players[s.Player()].Attempt(o)
	made, lastMade := 0, false
	for range n {
		lastMade = g.Rng.Float64() < pct
		if lastMade {
			made++
		}
	}
	g.emit(Event{Team: off, From: s, To: o, Made: made, Attempts: n, Points: made * pts})
	switch {
	case lastMade:
		return g.turnover(off, model.Inbound)
	case g.Rng.Float64() < g.Teams[off].OReb:
		g.clock = orebClock
		return off, model.Rebound
	}
	return g.turnover(off, model.Rebound)
}

// turnover hands the ball to the other team with a fresh shot clock.
func (g *Game) turnover(off int, entry model.State) (int, model.State) {
	g.clock = shotClock
	return 1 - off, entry
}

func (g *Game) advance(dt float64) {
	g.t += dt
	g.clock -= dt
}

func (g *Game) emit(e Event) {
	g.score[e.Team] += e.Points
	if g.Emit != nil {
		e.Game, e.Period, e.Time, e.Chain, e.Score = g.ID, g.period, g.t, g.chain, g.score
		g.Emit(e)
	}
}
