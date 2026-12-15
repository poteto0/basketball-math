package model

// Counter accumulates observed transitions for maximum-likelihood estimation
// of a team's chain: P_ij = (n_ij + alpha) / sum_k (n_ik + alpha) over allowed k.
type Counter struct {
	N     [NumStates][NumStates]float64
	start [NumStates]float64
	// made/att per player per outcome (Shot2, Shot3, Foul) for shooting %.
	made, att [NumPlayers][NumStates]float64
}

// Chain records an entry and the sequence of transitions of one chain.
func (c *Counter) Chain(states []State) {
	if len(states) == 0 {
		return
	}
	c.start[states[0]]++
	for k := 1; k < len(states); k++ {
		c.N[states[k-1]][states[k]]++
	}
}

// Shot records a shot (or free-throw pair: made counts made free throws out of 2).
func (c *Counter) Shot(player int, o State, made, attempts float64) {
	c.made[player][o] += made
	c.att[player][o] += attempts
}

// Estimate builds a Team from the counts with additive (Dirichlet) smoothing
// alpha applied to every structurally allowed transition.
func (c *Counter) Estimate(name string, alpha float64) (*Team, error) {
	t := &Team{Name: name}
	for s := State(0); s < firstOutcome; s++ {
		for to := firstPlayer; to < NumStates; to++ {
			if to == s || (s.IsEntry() && to.IsOutcome()) {
				continue
			}
			t.P[s][to] = c.N[s][to] + alpha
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
