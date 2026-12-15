package model

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/poteto0/basketball-math/common/event"
	"github.com/poteto0/basketball-math/common/game"
)

func sample(t *testing.T) Config {
	t.Helper()
	c, err := LoadConfig("../configs/sample.json")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestNewTeamKeepsAverageMamba(t *testing.T) {
	for _, n := range []int{0, 1, 2, 5} {
		c := sample(t)
		c.MambaNum, c.MambaMental = n, 0.9
		tm := NewTeam(c)
		sum := 0.0
		for i, p := range tm.Players {
			sum += p.Mamba
			if p.Accuracy != p.Base {
				t.Errorf("player %d starts at accuracy %v, want base %v", i, p.Accuracy, p.Base)
			}
		}
		if n < NumPlayers && math.Abs(sum/NumPlayers-TeamMamba) > 1e-12 {
			t.Errorf("mamba_num=%d: average mamba %v", n, sum/NumPlayers)
		}
	}
}

func TestSelectionProbs(t *testing.T) {
	tm := NewTeam(sample(t))
	if _, fb := tm.SelectionProbs(); fb != 1 {
		t.Fatalf("all mental 0: fallback %v, want 1", fb)
	}
	for i := range tm.Players {
		tm.Players[i].Mental = float64(i + 1) // sum 15, OT 0.5
	}
	p, fb := tm.SelectionProbs()
	if math.Abs(p[4]-5/15.5) > 1e-12 || math.Abs(fb-0.5/15.5) > 1e-12 {
		t.Fatalf("p=%v fallback=%v", p, fb)
	}
}

func TestShotUpdates(t *testing.T) {
	c := sample(t)
	tm := NewTeam(c)
	ace, role := &tm.Players[0], &tm.Players[1]
	ace.Mental, role.Mental = 1, 1

	tm.Result(P1, Shot, 0, 1) // ace (mamba 1) misses
	if ace.Mental != 1 {
		t.Errorf("mamba=1 must not lose mental on a miss, got %v", ace.Mental)
	}
	if role.Mental != 1+c.HealRate {
		t.Errorf("non-shooter heals to %v, got %v", 1+c.HealRate, role.Mental)
	}
	l := 1 / (1 + math.Exp(-c.LogisticK*(1-c.LogisticX0)))
	if want := ace.Base + c.ShotAccuracyRate*l*(0-ace.Base); math.Abs(ace.Accuracy-want) > 1e-12 {
		t.Errorf("accuracy %v, want %v", ace.Accuracy, want)
	}

	tm.Result(P2, Shot, 0, 1) // role player misses
	if want := 1 + c.HealRate - 2*c.MentalCoefficient*(1-role.Mamba); math.Abs(role.Mental-want) > 1e-12 {
		t.Errorf("role mental %v, want %v", role.Mental, want)
	}
	tm.Result(P2, Shot, 1, 1)
	if role.Made != 1 || role.Attempts != 2 {
		t.Errorf("role stats %d/%d", role.Made, role.Attempts)
	}
}

func TestGameRunsMambaModel(t *testing.T) {
	tm := NewTeam(sample(t))
	shots := 0
	g := &game.Game[State]{Team: "mamba", Offense: tm, Rules: game.NBA, Rng: rand.New(rand.NewPCG(1, 2)),
		Possessions: 100, Recorder: event.RecorderFunc(func(e event.Event) error {
			if e.Attempts > 0 {
				shots++
			}
			for _, p := range tm.Players {
				if p.Mental < 0 {
					t.Fatalf("negative mental %v", p.Mental)
				}
			}
			return nil
		})}
	r, err := g.Play()
	if err != nil {
		t.Fatal(err)
	}
	if shots != 100 || r.Chains != 100 {
		t.Fatalf("one shot per possession expected: %d shots, %d chains", shots, r.Chains)
	}
	att := 0
	for _, p := range tm.Players {
		att += p.Attempts
	}
	if att == 0 || att > 100 {
		t.Fatalf("player attempts %d", att)
	}
}
