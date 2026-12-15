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
	w, err := NewCSVWriter(&buf, teams[0].Name, teams[1].Name)
	if err != nil {
		t.Fatal(err)
	}
	var last Event
	var pts [2]int
	g := &Game{Teams: [2]*model.Team{teams[0], teams[1]}, Rng: rand.New(rand.NewPCG(5, 6)), ID: 1}
	g.Emit = func(e Event) {
		if e.Time < last.Time {
			t.Fatalf("time went backwards: %v -> %v", last.Time, e.Time)
		}
		pts[e.Team] += e.Points
		last = e
		if err := w.Write(e); err != nil {
			t.Fatal(err)
		}
	}
	r := g.Play()
	if r.Score != pts || r.Score != last.Score {
		t.Fatalf("score mismatch: result %v, summed %v, last event %v", r.Score, pts, last.Score)
	}
	if r.Score[0] == r.Score[1] || last.Time < 4*periodLen-60 {
		t.Fatalf("game ended early or tied: %v at %.0fs", r.Score, last.Time)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	order, counters, err := ReadCounters(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != 2 {
		t.Fatalf("teams in log: %v", order)
	}
	for _, name := range order {
		if _, err := counters[name].Estimate(name, 1); err != nil {
			t.Fatal(err)
		}
	}
}
