package model

import (
	"math"
	"math/rand/v2"
	"testing"
)

func loadTeams(t *testing.T) []*Team {
	t.Helper()
	teams, err := LoadTeams("../configs/teams.json")
	if err != nil {
		t.Fatal(err)
	}
	return teams
}

func TestInvert(t *testing.T) {
	a := [][]float64{{4, 7, 2}, {3, 6, 1}, {2, 5, 3}}
	inv, err := invert(a)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		for j := range a {
			s := 0.0
			for k := range a {
				s += a[i][k] * inv[k][j]
			}
			want := 0.0
			if i == j {
				want = 1
			}
			if math.Abs(s-want) > 1e-9 {
				t.Fatalf("A*inv(A)[%d][%d] = %v", i, j, s)
			}
		}
	}
}

// walk samples one chain from the team's start distribution.
func walk(tm *Team, rng *rand.Rand) []State {
	pick := func(row []float64) State {
		u := rng.Float64()
		for s, p := range row {
			if u -= p; u < 0 {
				return State(s)
			}
		}
		return Turnover
	}
	path := []State{pick(tm.Start[:])}
	for !path[len(path)-1].IsOutcome() {
		path = append(path, pick(tm.P[path[len(path)-1]][:]))
	}
	return path
}

// Closed-form EPP, pass count and flow centrality must match Monte Carlo.
func TestAnalysisMatchesMonteCarlo(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, tm := range loadTeams(t) {
		a, err := tm.Analyze()
		if err != nil {
			t.Fatal(err)
		}
		const n = 200000
		var pts, passes float64
		var through [NumPlayers]float64
		for range n {
			path := walk(tm, rng)
			passes += float64(len(path) - 3) // entry, first touch, outcome
			var seen [NumPlayers]bool
			for _, s := range path {
				if s.IsPlayer() {
					seen[s.Player()] = true
				}
			}
			for i, ok := range seen {
				if ok {
					through[i]++
				}
			}
			pts += tm.ShotValue(path[len(path)-2].Player(), path[len(path)-1])
		}
		check := func(name string, got, want float64) {
			if math.Abs(got-want) > 0.01 {
				t.Errorf("%s %s: monte carlo %.4f, closed form %.4f", tm.Name, name, got, want)
			}
		}
		check("EPP", pts/n, a.EPP)
		check("passes", passes/n, a.Passes)
		for i, p := range a.Players {
			check("flow "+p.Name, through[i]/n, p.FlowCentrality)
		}
	}
}

// Maximum-likelihood estimation from sampled chains recovers P.
func TestEstimateRecoversMatrix(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	tm := loadTeams(t)[0]
	var c Counter
	for range 100000 {
		c.Chain(walk(tm, rng))
	}
	est, err := c.Estimate(tm.Name, 0)
	if err != nil {
		t.Fatal(err)
	}
	for s := range Shot2 {
		for to := range NumStates {
			if d := math.Abs(est.P[s][to] - tm.P[s][to]); d > 0.01 {
				t.Errorf("P[%s][%s]: est %.3f, true %.3f", s, to, est.P[s][to], tm.P[s][to])
			}
		}
	}
}

func TestNormalizeRejectsInvalidChains(t *testing.T) {
	cases := map[string]func(*Team){
		"self loop":        func(t *Team) { t.P[PG][PG] = 1 },
		"entry to outcome": func(t *Team) { t.P[Inbound][Shot2] = 1 },
		"empty row":        func(t *Team) { t.P[C] = [NumStates]float64{} },
	}
	for name, mutate := range cases {
		tm := loadTeams(t)[0]
		mutate(tm)
		if tm.Normalize() == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
