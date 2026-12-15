package model

import (
	"io"

	"github.com/poteto0/basketball-math/common/event"
)

// Counter accumulates observed transitions for maximum-likelihood estimation
// of a team's chain: P_ij = (n_ij + alpha) / sum_k (n_ik + alpha) over allowed k.
type Counter struct {
	N     [NumStates][NumStates]float64
	start [NumStates]float64
	// made/att per player per outcome, for shooting percentages.
	made, att [NumPlayers][NumStates]float64
}

// Step records one transition. An entry state can only start a chain, so it
// also counts towards the start distribution.
func (c *Counter) Step(from, to State) {
	if from.IsEntry() {
		c.start[from]++
	}
	c.N[from][to]++
}

// Chain records every transition of a chain.
func (c *Counter) Chain(states []State) {
	for k := 1; k < len(states); k++ {
		c.Step(states[k-1], states[k])
	}
}

// Shot records made out of attempts for a player ending a chain in outcome o.
func (c *Counter) Shot(player int, o State, made, attempts int) {
	c.made[player][o] += float64(made)
	c.att[player][o] += float64(attempts)
}

// Estimate builds a Team from the counts with additive (Dirichlet) smoothing
// alpha applied to every structurally allowed transition.
func (c *Counter) Estimate(name string, alpha float64) (*Team, error) {
	t := &Team{Name: name}
	for s := State(0); s < firstOutcome; s++ {
		for to := State(0); to < NumStates; to++ {
			if allowed(s, to) {
				t.P[s][to] = c.N[s][to] + alpha
			}
		}
	}
	for _, e := range Entries {
		t.Start[e] = c.start[e] + alpha
	}
	for i := range t.Players {
		t.Players[i] = Player{
			Name: PlayerState(i).String(),
			FG2:  ratio(c.made[i][Shot2], c.att[i][Shot2]),
			FG3:  ratio(c.made[i][Shot3], c.att[i][Shot3]),
			FT:   ratio(c.made[i][Foul], c.att[i][Foul]),
		}
	}
	return t, t.Normalize()
}

func ratio(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

// CountLog streams an event log into one Counter per team.
// The returned slice keeps the order in which teams first appear.
func CountLog(r io.Reader) ([]string, map[string]*Counter, error) {
	var order []string
	counters := map[string]*Counter{}
	err := event.ReadCSV(r, func(e event.Event) error {
		from, err := ParseState(e.From)
		if err != nil {
			return err
		}
		to, err := ParseState(e.To)
		if err != nil {
			return err
		}
		c := counters[e.Team]
		if c == nil {
			c = &Counter{}
			counters[e.Team] = c
			order = append(order, e.Team)
		}
		c.Step(from, to)
		if e.Attempts > 0 {
			c.Shot(from.Player(), to, e.Made, e.Attempts)
		}
		return nil
	})
	return order, counters, err
}
