package model

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

// Player holds the shooting/holding parameters of one position.
type Player struct {
	Name string  `json:"name"`
	FG2  float64 `json:"fg2"`  // 2pt field goal %
	FG3  float64 `json:"fg3"`  // 3pt field goal %
	FT   float64 `json:"ft"`   // free throw %
	Hold float64 `json:"hold"` // mean ball-holding time [s]
}

// Team is a Markov offense: transition matrix P plus per-player parameters.
type Team struct {
	Name    string
	Players [NumPlayers]Player
	P       [NumStates][NumStates]float64
	// Start is the distribution over entry states for a chain.
	Start [NumStates]float64
	// OReb is the offensive rebound probability after a missed shot.
	OReb float64
}

type teamJSON struct {
	Name        string                        `json:"name"`
	Players     []Player                      `json:"players"`
	Transitions map[string]map[string]float64 `json:"transitions"`
	Start       map[string]float64            `json:"start"`
	OReb        float64                       `json:"oreb"`
}

// LoadTeams reads a JSON array of team definitions.
func LoadTeams(path string) ([]*Team, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw []teamJSON
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	teams := make([]*Team, len(raw))
	for i, r := range raw {
		if teams[i], err = r.build(); err != nil {
			return nil, fmt.Errorf("team %q: %w", r.Name, err)
		}
	}
	return teams, nil
}

func (r teamJSON) build() (*Team, error) {
	if len(r.Players) != NumPlayers {
		return nil, fmt.Errorf("need %d players, got %d", NumPlayers, len(r.Players))
	}
	t := &Team{Name: r.Name, OReb: r.OReb}
	copy(t.Players[:], r.Players)
	for from, row := range r.Transitions {
		f, err := ParseState(from)
		if err != nil {
			return nil, err
		}
		for to, w := range row {
			s, err := ParseState(to)
			if err != nil {
				return nil, err
			}
			t.P[f][s] = w
		}
	}
	for name, w := range r.Start {
		s, err := ParseState(name)
		if err != nil {
			return nil, err
		}
		t.Start[s] = w
	}
	return t, t.Normalize()
}

// Normalize rescales every transient row of P and the start vector to sum to 1
// and validates the chain structure.
func (t *Team) Normalize() error {
	for s := State(0); s < firstOutcome; s++ {
		if err := normalize(t.P[s][:], s.String()); err != nil {
			return err
		}
		for to, p := range t.P[s] {
			if p != 0 && !allowed(s, State(to)) {
				return fmt.Errorf("transition %s->%s is not allowed", s, State(to))
			}
		}
	}
	return normalize(t.Start[:firstPlayer], "start")
}

func normalize(row []float64, name string) error {
	sum := 0.0
	for _, w := range row {
		if w < 0 || math.IsNaN(w) {
			return fmt.Errorf("row %s has invalid weight %v", name, w)
		}
		sum += w
	}
	if sum == 0 {
		return fmt.Errorf("row %s is empty", name)
	}
	for i := range row {
		row[i] /= sum
	}
	return nil
}

// allowed reports whether the chain structure permits from->to: no self loops,
// never back into an entry state, and entries must pass to a player first.
func allowed(from, to State) bool {
	return from != to && !to.IsEntry() && !(from.IsEntry() && to.IsOutcome())
}

// Attempt describes how outcome o is scored: the number of attempts, the success
// probability of each and the points per make. A shooting foul is two free throws.
func (p Player) Attempt(o State) (attempts int, pct float64, pts int) {
	switch o {
	case Shot2:
		return 1, p.FG2, 2
	case Shot3:
		return 1, p.FG3, 3
	case Foul:
		return 2, p.FT, 1
	}
	return 0, 0, 0
}

// ShotValue returns the expected points of player i ending the chain in outcome o.
func (t *Team) ShotValue(i int, o State) float64 {
	n, pct, pts := t.Players[i].Attempt(o)
	return float64(n*pts) * pct
}
