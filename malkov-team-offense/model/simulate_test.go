package model

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/poteto0/basketball-math/common/event"
	"github.com/poteto0/basketball-math/common/game"
)

// A simulated game log round-trips through CSV into estimable counters.
func TestSimulatedLogIsEstimable(t *testing.T) {
	teams := loadTeams(t)
	var buf bytes.Buffer
	w, err := event.NewCSV(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, team := range teams {
		g := &game.Game[State]{Team: team.Name, Offense: team, Rules: game.NBA,
			Rng: rand.New(rand.NewPCG(5, 6)), ID: 1, Possessions: 100, Recorder: w}
		if _, err := g.Play(); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	order, counters, err := CountLog(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != len(teams) {
		t.Fatalf("teams in log: %v", order)
	}
	for _, name := range order {
		if _, err := counters[name].Estimate(name, 1); err != nil {
			t.Fatal(err)
		}
	}
}
