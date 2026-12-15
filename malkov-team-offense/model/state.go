// Package model implements the team-offense Markov chain of
// Fewell et al. (2012), "Basketball Teams as Strategic Networks", PLoS ONE 7(11): e47445.
//
// A possession chain starts in an entry state (inbound, rebound, steal), moves
// between the five players by passes, and is absorbed by an outcome
// (2pt attempt, 3pt attempt, shooting foul, turnover).
package model

import "fmt"

// State indexes the nodes of the chain.
type State int

const (
	Inbound State = iota
	Rebound
	Steal
	PG
	SG
	SF
	PF
	C
	Shot2
	Shot3
	Foul
	Turnover
	NumStates
)

const (
	NumPlayers   = 5
	firstEntry   = Inbound
	firstPlayer  = PG
	firstOutcome = Shot2
)

var stateNames = [NumStates]string{"IN", "RB", "ST", "PG", "SG", "SF", "PF", "C", "SHOT2", "SHOT3", "FOUL", "TO"}

func (s State) String() string { return stateNames[s] }

func (s State) IsEntry() bool   { return s >= firstEntry && s < firstPlayer }
func (s State) IsPlayer() bool  { return s >= firstPlayer && s < firstOutcome }
func (s State) IsOutcome() bool { return s >= firstOutcome && s < NumStates }

// Player returns the player index 0..4 of a player state.
func (s State) Player() int { return int(s - firstPlayer) }

// PlayerState returns the State of player index i (0..4).
func PlayerState(i int) State { return firstPlayer + State(i) }

// ParseState converts a state name such as "PG" or "SHOT3" into a State.
func ParseState(name string) (State, error) {
	for i, n := range stateNames {
		if n == name {
			return State(i), nil
		}
	}
	return 0, fmt.Errorf("unknown state %q", name)
}

// Entries, Players and Outcomes list the states of each kind.
var (
	Entries  = []State{Inbound, Rebound, Steal}
	Players  = []State{PG, SG, SF, PF, C}
	Outcomes = []State{Shot2, Shot3, Foul, Turnover}
)
