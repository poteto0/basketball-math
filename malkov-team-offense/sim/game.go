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
var entryTime = map[model.State]float64{model.Inbound: 7, model.Rebound: 4, model.Steal: 2.5}

// Event is one transition of the chain, logged at the moment it completes.
type Event struct {
	Game   int
	Period int
	Time   float64 // elapsed game seconds
	Team   int     // 0 = home, 1 = away (offense)
	Chain  int     // chain id within the game
	From   model.State
	To     model.State
	Result string // "made", "miss", "1/2" ... for outcomes; "shotclock" for violations
	Points int
	Score  [2]int // score after the event
}

// Game simulates one game. emit, if non-nil, receives every event.
type Game struct {
	Teams [2]*model.Team
	Rng   *rand.Rand
	ID    int
	Emit  func(Event)

	score  [2]int
	t      float64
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
	g.score, g.t, g.period = [2]int{}, 0, 0
	end := 0.0
	off := 0
	for {
		g.period++
		if g.period <= 4 {
			end += periodLen
		} else {
			end += overtimeLen
		}
		off = (g.period + 1) % 2 // alternate the opening inbound
		entry, clock := model.Inbound, shotClock
		for g.t < end {
			off, entry, clock = g.possession(off, entry, clock, end)
		}
		if g.period >= 4 && g.score[0] != g.score[1] {
			return Result{Score: g.score, Chains: g.chains}
		}
	}
}

// possession plays one chain and returns who has the ball next and how.
func (g *Game) possession(off int, entry model.State, clock, end float64) (int, model.State, float64) {
	team := g.Teams[off]
	g.chain++
	g.chains[off]++
	s := entry
	g.advance(entryTime[entry], &clock)
	if g.t >= end {
		g.t = end
		return off, model.Inbound, shotClock
	}
	for {
		next := g.sample(team.P[s][:])
		if s.IsPlayer() {
			hold := math.Max(minHold, g.Rng.ExpFloat64()*team.Players[s.Player()].Hold)
			if hold >= clock || g.t+hold >= end {
				if hold >= clock && g.t+clock < end {
					g.advance(clock, &clock)
					g.emit(off, s, model.Turnover, "shotclock", 0)
					return 1 - off, model.Steal, shotClock
				}
				g.t = end // period expires while holding
				return off, model.Inbound, shotClock
			}
			g.advance(hold, &clock)
		}
		if !next.IsOutcome() {
			g.emit(off, s, next, "", 0)
			s = next
			continue
		}
		return g.finish(off, s, next)
	}
}

// finish resolves an outcome state reached from player state s.
func (g *Game) finish(off int, s, o model.State) (int, model.State, float64) {
	p := g.Teams[off].Players[s.Player()]
	var made bool
	switch o {
	case model.Turnover:
		g.emit(off, s, o, "", 0)
		return 1 - off, model.Steal, shotClock
	case model.Shot2, model.Shot3:
		pct, pts := p.FG2, 2
		if o == model.Shot3 {
			pct, pts = p.FG3, 3
		}
		made = g.Rng.Float64() < pct
		if made {
			g.emit(off, s, o, "made", pts)
		} else {
			g.emit(off, s, o, "miss", 0)
		}
	case model.Foul:
		n := 0
		made = false
		for range 2 {
			made = g.Rng.Float64() < p.FT
			if made {
				n++
			}
		}
		g.emit(off, s, o, []string{"0/2", "1/2", "2/2"}[n], n)
	}
	if made {
		return 1 - off, model.Inbound, shotClock
	}
	if g.Rng.Float64() < g.Teams[off].OReb {
		return off, model.Rebound, orebClock
	}
	return 1 - off, model.Rebound, shotClock
}

func (g *Game) advance(dt float64, clock *float64) {
	g.t += dt
	*clock -= dt
}

func (g *Game) emit(off int, from, to model.State, result string, pts int) {
	g.score[off] += pts
	if g.Emit != nil {
		g.Emit(Event{Game: g.ID, Period: g.period, Time: g.t, Team: off, Chain: g.chain,
			From: from, To: to, Result: result, Points: pts, Score: g.score})
	}
}

func (g *Game) sample(row []float64) model.State {
	u := g.Rng.Float64()
	for s, p := range row {
		if u < p {
			return model.State(s)
		}
		u -= p
	}
	for s := len(row) - 1; s >= 0; s-- { // guard against rounding
		if row[s] > 0 {
			return model.State(s)
		}
	}
	panic("empty transition row")
}
