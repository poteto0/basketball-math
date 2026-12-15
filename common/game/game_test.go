package game

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/poteto0/basketball-math/common/event"
)

type st string

func (s st) String() string { return string(s) }

// shooter: inbound, one dribble of 5 s, then always a 2pt shot at 50%.
type shooter struct{ hold float64 }

func (shooter) Entry(*rand.Rand, bool) st { return "IN" }
func (s shooter) Step(x st, _ *rand.Rand) (st, float64) {
	if x == "IN" {
		return "P", 1
	}
	return "SHOT2", s.hold
}
func (shooter) End(_, to st) (Outcome, bool) { return Outcome{1, 0.5, 2}, to == "SHOT2" }
func (shooter) ORebProb() float64            { return 0.3 }

func TestGameScoresAndLogs(t *testing.T) {
	var log []event.Event
	g := &Game[st]{Team: "T", Offense: shooter{hold: 5}, Rules: NBA, Rng: rand.New(rand.NewPCG(1, 2)),
		ID: 1, Possessions: 1000, Recorder: event.RecorderFunc(func(e event.Event) error {
			log = append(log, e)
			return nil
		})}
	r, err := g.Play()
	if err != nil {
		t.Fatal(err)
	}
	last := log[len(log)-1]
	if last.Score != r.Points || last.Possession != 1000 || last.Period != 4 {
		t.Fatalf("last event %+v, result %+v", last, r)
	}
	// Each chain is worth 1 point on average; chains per possession = 1/(1-0.5*0.3).
	if ppc := float64(r.Points) / float64(r.Chains); ppc < 0.93 || ppc > 1.07 {
		t.Errorf("points per chain %.3f, want ~1", ppc)
	}
	if cpp := float64(r.Chains) / 1000; cpp < 1.12 || cpp > 1.23 {
		t.Errorf("chains per possession %.3f, want ~1.176", cpp)
	}
}

func TestShotClockViolation(t *testing.T) {
	var log []event.Event
	g := &Game[st]{Offense: shooter{hold: 30}, Rules: NBA, Rng: rand.New(rand.NewPCG(1, 2)),
		Possessions: 1, Recorder: event.RecorderFunc(func(e event.Event) error {
			log = append(log, e)
			return nil
		})}
	if _, err := g.Play(); err != nil {
		t.Fatal(err)
	}
	last := log[len(log)-1]
	if last.To != event.Turnover || last.Note != event.ShotClock || last.Time != NBA.ShotClock {
		t.Fatalf("want shot clock violation at 24 s, got %+v", last)
	}
}

// learner counts results reported by the game.
type learner struct {
	shooter
	made, att int
}

func (l *learner) Result(_, _ st, made, attempts int) { l.made += made; l.att += attempts }

func TestLearnerSeesResults(t *testing.T) {
	l := &learner{shooter: shooter{hold: 5}}
	g := &Game[st]{Offense: l, Rules: NBA, Rng: rand.New(rand.NewPCG(1, 2)), Possessions: 100}
	r, err := g.Play()
	if err != nil {
		t.Fatal(err)
	}
	if l.att != r.Chains || 2*l.made != r.Points {
		t.Fatalf("learner saw %d/%d, game had %d chains and %d points", l.made, l.att, r.Chains, r.Points)
	}
}

func TestResultsCSV(t *testing.T) {
	var buf strings.Builder
	w, err := NewResultsCSV(&buf, []string{"team"}, []string{"share"})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Record([]string{"A"}, 3, Result{Points: 101, Chains: 110}, 0.25); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if want := "team,game,points,chains,share\nA,3,101,110,0.2500\n"; buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}
