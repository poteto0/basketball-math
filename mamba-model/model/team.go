package model

import (
	"math"
	"math/rand/v2"

	"github.com/poteto0/basketball-math/common/game"
	"github.com/poteto0/basketball-math/common/prob"
)

// State is a node of a possession: inbound -> shooter (or fallback) -> shot.
type State int

const (
	Inbound State = iota
	P1
	P2
	P3
	P4
	P5
	Fallback // nobody is selected: the team runs a low-quality fallback offense
	Shot
	NumStates
)

const (
	NumPlayers = 5
	Ace        = 0 // index of the ace (P1)
)

var stateNames = [NumStates]string{"IN", "P1", "P2", "P3", "P4", "P5", "OT", "SHOT2"}

func (s State) String() string { return stateNames[s] }
func (s State) IsPlayer() bool { return s >= P1 && s <= P5 }

// Nominal time per step; the model has no clock pressure.
const (
	entryTime = 6.0
	shotTime  = 6.0
)

// Player is the state of one player.
type Player struct {
	Base     float64 // s_p^base
	Mamba    float64 // mamba mentality in [0, 1]
	Mental   float64 // mt >= 0
	Accuracy float64 // s_p(n)
	Made     int
	Attempts int
}

// Team is the mamba model. It implements game.Offense and game.Learner.
type Team struct {
	Players [NumPlayers]Player
	cfg     Config
}

var (
	_ game.Offense[State] = (*Team)(nil)
	_ game.Learner[State] = (*Team)(nil)
)

// SelectionProbs returns P(i) = mt_i / (OT + sum_j mt_j) for each player, and
// the remaining probability of the fallback offense.
func (t *Team) SelectionProbs() (p [NumPlayers]float64, fallback float64) {
	sum := 0.0
	for _, pl := range t.Players {
		sum += pl.Mental
	}
	fallback = 1
	for i, pl := range t.Players {
		p[i] = pl.Mental / (t.cfg.OT + sum)
		fallback -= p[i]
	}
	return p, fallback
}

func (t *Team) Entry(*rand.Rand, bool) State { return Inbound }

func (t *Team) Step(s State, rng *rand.Rand) (State, float64) {
	if s != Inbound {
		return Shot, shotTime
	}
	p, fb := t.SelectionProbs()
	return State(prob.Sample(append(p[:], fb), rng)) + P1, entryTime
}

// End scores a 2pt attempt at the shooter's current accuracy.
func (t *Team) End(from, to State) (game.Outcome, bool) {
	if to != Shot {
		return game.Outcome{}, false
	}
	pct := t.cfg.FallbackShotPercentage
	if from.IsPlayer() {
		pct = t.Players[from-P1].Accuracy
	}
	return game.Outcome{Attempts: 1, Pct: pct, Points: 2}, true
}

func (t *Team) ORebProb() float64 { return 0 }

// Result updates the shooter's accuracy and mental; everybody else heals.
func (t *Team) Result(from, _ State, made, attempts int) {
	for i := range t.Players {
		p := &t.Players[i]
		if from.IsPlayer() && int(from-P1) == i && attempts > 0 {
			t.shot(p, made > 0)
		} else {
			p.Mental += t.cfg.Eta * t.cfg.HealRate
		}
		p.Mental = math.Max(p.Mental, 0)
	}
}

// shot applies
//
//	s_p(n) = s_base + eta_p * L(n) * (acc(n) - s_base),  L(n) = 1 / (1 + e^{-k (n - n_d)})
//	dmt    = +eta * s_base (made),  -2 eta (1 - mamba) (missed)
//
// Non-shooters recover eta * heal_rate (see Result).
func (t *Team) shot(p *Player, made bool) {
	p.Attempts++
	if made {
		p.Made++
	}
	acc := float64(p.Made) / float64(p.Attempts)
	l := 1 / (1 + math.Exp(-t.cfg.LogisticK*(float64(p.Attempts)-t.cfg.LogisticOffset)))
	p.Accuracy = p.Base + t.cfg.EtaP*l*(acc-p.Base)
	if made {
		p.Mental += t.cfg.Eta * p.Base
	} else {
		p.Mental -= 2 * t.cfg.Eta * (1 - p.Mamba)
	}
}
