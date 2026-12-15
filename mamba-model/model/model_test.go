package model

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/poteto0/basketball-math/common/event"
	"github.com/poteto0/basketball-math/common/game"
)

func TestDefaultConfigFile(t *testing.T) {
	c, err := LoadConfig("../configs/default.json")
	if err != nil {
		t.Fatal(err)
	}
	if c != Default {
		t.Fatalf("configs/default.json %+v differs from Default %+v", c, Default)
	}
}

func TestNewTeam(t *testing.T) {
	for _, m := range []float64{0.3, 0.5, 0.7, 0.9} {
		c := Default
		c.AceMamba = m
		tm := NewTeam(c)
		sum := 0.0
		for i, p := range tm.Players {
			sum += p.Mamba
			if p.Accuracy != p.Base || p.Mental != c.InitialMental {
				t.Errorf("player %d starts at %+v", i, p)
			}
		}
		if math.Abs(sum-c.TeamMamba) > 1e-12 || tm.Players[Ace].Mamba != m || tm.Players[Ace].Base != c.AceShotBase {
			t.Errorf("ace mamba %v: team %+v", m, tm.Players)
		}
	}
	c := Default
	c.TeamMamba = 5 // role mamba (5 - 0.9)/4 > 1
	if c.Validate() == nil {
		t.Error("role mamba above 1 should be rejected")
	}
}

func TestSelectionProbs(t *testing.T) {
	tm := NewTeam(Default) // all mental 1: P(i) = 1 / 5.5
	p, fb := tm.SelectionProbs()
	if math.Abs(p[0]-1/5.5) > 1e-12 || math.Abs(fb-0.5/5.5) > 1e-12 {
		t.Fatalf("p=%v fallback=%v", p, fb)
	}
}

func TestShotUpdates(t *testing.T) {
	c := Default
	tm := NewTeam(c)
	ace, role := &tm.Players[Ace], &tm.Players[1]

	tm.Result(P1, Shot, 0, 1) // ace (mamba 0.9) misses
	if want := 1 - 2*c.Eta*(1-0.9); math.Abs(ace.Mental-want) > 1e-12 {
		t.Errorf("ace mental %v, want %v", ace.Mental, want)
	}
	if want := 1 + c.Eta*c.HealRate; math.Abs(role.Mental-want) > 1e-12 {
		t.Errorf("non-shooter heals to %v, got %v", want, role.Mental)
	}
	l := 1 / (1 + math.Exp(-(1 - c.LogisticOffset)))
	if want := ace.Base + c.EtaP*l*(0-ace.Base); math.Abs(ace.Accuracy-want) > 1e-12 {
		t.Errorf("accuracy %v, want %v", ace.Accuracy, want)
	}

	before := role.Mental
	tm.Result(P2, Shot, 1, 1) // role player makes
	if want := before + c.Eta*role.Base; math.Abs(role.Mental-want) > 1e-12 || role.Made != 1 {
		t.Errorf("role mental %v (want %v), made %d", role.Mental, want, role.Made)
	}

	for range 100 { // mental never goes below 0
		tm.Result(P2, Shot, 0, 1)
	}
	if role.Mental != 0 {
		t.Errorf("mental floor: %v", role.Mental)
	}
}

func TestGameRunsMambaModel(t *testing.T) {
	tm := NewTeam(Default)
	shots := 0
	g := &game.Game[State]{Team: "mamba", Offense: tm, Rules: game.NBA, Rng: rand.New(rand.NewPCG(1, 2)),
		Possessions: 100, Recorder: event.RecorderFunc(func(e event.Event) error {
			if e.Attempts > 0 {
				shots++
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
}
