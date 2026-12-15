package model

import "math"

// Analysis contains the closed-form properties of a team's absorbing chain.
//
// With transient states T (entries + players) and absorbing outcomes A,
// P = [[Q, R], [0, I]], the fundamental matrix N = (I - Q)^-1 gives expected
// visit counts and B = N R the absorption probabilities.
type Analysis struct {
	Team string `json:"team"`
	// EPP is the expected points per chain (possession segment).
	EPP float64 `json:"epp"`
	// Passes is the expected number of passes per chain.
	Passes float64 `json:"passes"`
	// Outcome[o] is the probability that a chain ends in outcome o.
	Outcome map[string]float64 `json:"outcome"`
	Players []PlayerMetrics    `json:"players"`
	// Flow[i][j] is the expected number of passes i->j per chain.
	Flow [NumPlayers][NumPlayers]float64 `json:"flow"`
	// TeamEntropy is the visit-weighted mean of player entropies (bits):
	// the entropy rate of ball movement.
	TeamEntropy float64 `json:"team_entropy"`
	// Clustering is the mean weighted clustering coefficient of the pass network.
	Clustering float64 `json:"clustering"`
	// Uphill is the share of passes going to a more efficient shooter.
	Uphill float64 `json:"uphill"`
}

// PlayerMetrics are node-level statistics of the pass network.
type PlayerMetrics struct {
	Name string `json:"name"`
	// Visits is the expected number of ball touches per chain.
	Visits float64 `json:"visits"`
	// FlowCentrality is the probability that a chain passes through the player.
	FlowCentrality float64 `json:"flow_centrality"`
	// ShotShare is the fraction of chains ending with this player's shot or foul.
	ShotShare float64 `json:"shot_share"`
	// Efficiency is the expected points per attempt (shots and shooting fouls).
	Efficiency float64 `json:"efficiency"`
	InDegree   float64 `json:"in_degree"`
	OutDegree  float64 `json:"out_degree"`
	// Entropy is the Shannon entropy (bits) of the player's outgoing transitions.
	Entropy    float64 `json:"entropy"`
	Clustering float64 `json:"clustering"`
}

const numTransient = int(firstOutcome)

// Fundamental returns N = (I - Q)^-1 over the transient states.
func (t *Team) Fundamental() ([][]float64, error) {
	a := make([][]float64, numTransient)
	for i := range a {
		a[i] = make([]float64, numTransient)
		for j := range a[i] {
			a[i][j] = -t.P[i][j]
		}
		a[i][i]++
	}
	return invert(a)
}

// Analyze computes the closed-form chain properties and network metrics.
func (t *Team) Analyze() (*Analysis, error) {
	n, err := t.Fundamental()
	if err != nil {
		return nil, err
	}
	a := &Analysis{Team: t.Name, Outcome: map[string]float64{}, Players: make([]PlayerMetrics, NumPlayers)}

	// Expected visits v_j = sum_s pi_s N_sj and hitting probabilities h_sj = N_sj / N_jj.
	for i, ps := range Players {
		pm := &a.Players[i]
		pm.Name = t.Players[i].Name
		for _, e := range Entries {
			pm.Visits += t.Start[e] * n[e][ps]
			pm.FlowCentrality += t.Start[e] * n[e][ps] / n[ps][ps]
		}
		a.Passes += pm.Visits
	}
	a.Passes-- // every chain has one entry pass that is not counted as a pass

	for i, ps := range Players {
		pm := &a.Players[i]
		attempts := 0.0
		for _, o := range Outcomes {
			p := pm.Visits * t.P[ps][o]
			a.Outcome[o.String()] += p
			a.EPP += p * t.ShotValue(i, o)
			if o != Turnover {
				pm.ShotShare += p
				pm.Efficiency += t.P[ps][o] * t.ShotValue(i, o)
				attempts += t.P[ps][o]
			}
		}
		if attempts > 0 {
			pm.Efficiency /= attempts
		}
		pm.Entropy = entropy(t.P[ps][:])
		a.TeamEntropy += pm.Visits * pm.Entropy
		for j, pj := range Players {
			f := pm.Visits * t.P[ps][pj]
			a.Flow[i][j] = f
			pm.OutDegree += f
			a.Players[j].InDegree += f
		}
	}
	a.TeamEntropy /= a.Passes + 1

	up, total := 0.0, 0.0
	for i := range a.Flow {
		for j, f := range a.Flow[i] {
			total += f
			if a.Players[j].Efficiency > a.Players[i].Efficiency {
				up += f
			}
		}
	}
	if total > 0 {
		a.Uphill = up / total
	}

	cc := clustering(a.Flow)
	for i := range a.Players {
		a.Players[i].Clustering = cc[i]
		a.Clustering += cc[i] / NumPlayers
	}
	return a, nil
}

func entropy(p []float64) float64 {
	h := 0.0
	for _, x := range p {
		if x > 0 {
			h -= x * math.Log2(x)
		}
	}
	return h
}

// clustering returns the Onnela et al. weighted clustering coefficient of each
// node of the symmetrized pass network w_ij = f_ij + f_ji, normalized by max w.
func clustering(f [NumPlayers][NumPlayers]float64) [NumPlayers]float64 {
	var w [NumPlayers][NumPlayers]float64
	maxW := 0.0
	for i := range f {
		for j := range f {
			w[i][j] = f[i][j] + f[j][i]
			maxW = math.Max(maxW, w[i][j])
		}
	}
	var c [NumPlayers]float64
	if maxW == 0 {
		return c
	}
	for i := range w {
		k, sum := 0, 0.0
		for j := range w {
			if j == i || w[i][j] == 0 {
				continue
			}
			k++
			for l := range w {
				if l != i && l != j {
					sum += math.Cbrt(w[i][j] * w[j][l] * w[l][i] / (maxW * maxW * maxW))
				}
			}
		}
		if k > 1 {
			c[i] = sum / float64(k*(k-1))
		}
	}
	return c
}
