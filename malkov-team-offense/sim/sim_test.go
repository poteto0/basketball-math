package sim

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/poteto0/basketball-math/malkov-team-offense/model"
)

func TestGameLogIsConsistent(t *testing.T) {
	teams, err := model.LoadTeams("../configs/teams.json")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	w, err := NewCSVWriter(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, team := range teams {
		var last Event
		pts := 0
		g := &Game{Team: team, Rng: rand.New(rand.NewPCG(5, 6)), ID: 1, Possessions: 100}
		g.Emit = func(e Event) {
			if e.Time < last.Time || e.Possession < last.Possession {
				t.Fatalf("log went backwards: %+v -> %+v", last, e)
			}
			pts += e.Points
			last = e
			if err := w.Write(team.Name, e); err != nil {
				t.Fatal(err)
			}
		}
		r := g.Play()
		if r.Points != pts || r.Points != last.Score {
			t.Fatalf("%s: score mismatch: result %d, summed %d, last event %d", team.Name, r.Points, pts, last.Score)
		}
		if last.Possession != 100 || last.Period != 4 || r.Chains < 100 {
			t.Fatalf("%s: unexpected end %+v, chains %d", team.Name, last, r.Chains)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	order, counters, err := ReadCounters(&buf)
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
