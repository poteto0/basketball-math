// Command mamba simulates the mamba-mentality shot selection model.
//
//	mamba play  -config configs/default.json -mamba 0.9 -events out/events.csv -state out/state.csv
//	mamba sweep -config configs/default.json -mamba 0.9,0.7,0.5,0.3 -runs 10000
package main

import (
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/poteto0/basketball-math/common/event"
	"github.com/poteto0/basketball-math/common/game"
	"github.com/poteto0/basketball-math/mamba-model/model"
)

func main() {
	cmds := map[string]func([]string) error{"play": play, "sweep": sweep}
	if len(os.Args) < 2 || cmds[os.Args[1]] == nil {
		fmt.Fprintln(os.Stderr, "usage: mamba {play|sweep} [flags]")
		os.Exit(2)
	}
	if err := cmds[os.Args[1]](os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func newGame(t *model.Team, rng *rand.Rand, id, poss int) *game.Game[model.State] {
	return &game.Game[model.State]{Team: "mamba", Offense: t, Rules: game.NBA, Rng: rng, ID: id, Possessions: poss}
}

func newRng(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) }

func create(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return os.Create(path)
}

func ftoa(v float64) string { return strconv.FormatFloat(v, 'f', 4, 64) }

// stateRecorder writes every player's state after each shot.
type stateRecorder struct {
	team *model.Team
	w    *csv.Writer
}

func (s stateRecorder) Record(e event.Event) error {
	if e.Attempts == 0 {
		return nil
	}
	for i, p := range s.team.Players {
		err := s.w.Write([]string{strconv.Itoa(e.Possession), "P" + strconv.Itoa(i+1),
			ftoa(p.Mental), ftoa(p.Accuracy), strconv.Itoa(p.Made), strconv.Itoa(p.Attempts)})
		if err != nil {
			return err
		}
	}
	return nil
}

func play(args []string) error {
	fs := flag.NewFlagSet("play", flag.ExitOnError)
	cfgPath := fs.String("config", "configs/default.json", "model config")
	mamba := fs.Float64("mamba", -1, "ace mamba mentality (default: from config)")
	poss := fs.Int("possessions", 100, "possessions")
	events := fs.String("events", "out/events.csv", "event log CSV")
	state := fs.String("state", "out/state.csv", "player state CSV (after every shot)")
	seed := fs.Uint64("seed", 1, "random seed")
	fs.Parse(args)
	cfg, err := model.LoadConfig(*cfgPath)
	if err != nil {
		return err
	}
	if *mamba >= 0 {
		cfg.AceMamba = *mamba
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	ef, err := create(*events)
	if err != nil {
		return err
	}
	defer ef.Close()
	sf, err := create(*state)
	if err != nil {
		return err
	}
	defer sf.Close()
	ev, err := event.NewCSV(ef)
	if err != nil {
		return err
	}
	team := model.NewTeam(cfg)
	st := stateRecorder{team: team, w: csv.NewWriter(sf)}
	if err := st.w.Write([]string{"possession", "player", "mental", "accuracy", "made", "attempts"}); err != nil {
		return err
	}
	g := newGame(team, newRng(*seed), 1, *poss)
	g.Recorder = event.Multi{st, ev}
	r, err := g.Play()
	if err != nil {
		return err
	}
	st.w.Flush()
	if err := errors.Join(ev.Flush(), st.w.Error()); err != nil {
		return err
	}
	fmt.Printf("ace mamba %.2f: %d points in %d possessions\n", cfg.AceMamba, r.Points, *poss)
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "player\tmamba\tFGM/FGA\tFG%\tmental\taccuracy\t")
	for i, p := range team.Players {
		fmt.Fprintf(tw, "P%d\t%.3f\t%d/%d\t%.3f\t%.3f\t%.3f\t\n", i+1, p.Mamba, p.Made, p.Attempts,
			float64(p.Made)/math.Max(1, float64(p.Attempts)), p.Mental, p.Accuracy)
	}
	tw.Flush()
	fmt.Printf("logs: %s, %s\n", *events, *state)
	return nil
}

// Tracked quantities, per possession, averaged over runs (as Analysis/ave_plot.py).
var trackNames = []string{"score", "ace_mental", "role_mental", "ace_accuracy", "role_accuracy", "ace_made", "ace_miss"}

// tracker accumulates sum and sum of squares of every tracked quantity per possession.
type tracker struct {
	team       *model.Team
	sum, sumSq [][]float64 // [possession-1][quantity]
}

func newTracker(poss int) *tracker {
	t := &tracker{sum: make([][]float64, poss), sumSq: make([][]float64, poss)}
	for i := range poss {
		t.sum[i] = make([]float64, len(trackNames))
		t.sumSq[i] = make([]float64, len(trackNames))
	}
	return t
}

func (t *tracker) Record(e event.Event) error {
	if e.Attempts == 0 {
		return nil
	}
	ps := t.team.Players
	var roleMental, roleAcc float64
	for _, p := range ps[1:] {
		roleMental += p.Mental / (model.NumPlayers - 1)
		roleAcc += p.Accuracy / (model.NumPlayers - 1)
	}
	ace := ps[model.Ace]
	v := []float64{float64(e.Score), ace.Mental, roleMental, ace.Accuracy, roleAcc,
		float64(ace.Made), float64(ace.Attempts - ace.Made)}
	for k, x := range v {
		t.sum[e.Possession-1][k] += x
		t.sumSq[e.Possession-1][k] += x * x
	}
	return nil
}

func (t *tracker) write(w *csv.Writer, label string, runs int) error {
	n := float64(runs)
	for i := range t.sum {
		row := []string{label, strconv.Itoa(i + 1)}
		for k := range trackNames {
			mean := t.sum[i][k] / n
			row = append(row, ftoa(mean), ftoa(math.Sqrt(max(t.sumSq[i][k]/n-mean*mean, 0))))
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}

func sweep(args []string) error {
	fs := flag.NewFlagSet("sweep", flag.ExitOnError)
	cfgPath := fs.String("config", "configs/default.json", "model config (ace_mamba is swept)")
	mambas := fs.String("mamba", "0.9,0.7,0.5,0.3", "comma separated ace mamba values")
	runs := fs.Int("runs", 10000, "games per mamba value")
	poss := fs.Int("possessions", 100, "possessions per game")
	tracksPath := fs.String("tracks", "out/tracks.csv", "per-possession mean/sd over runs")
	results := fs.String("results", "out/games.csv", "per-game results CSV (for distributions)")
	seed := fs.Uint64("seed", 1, "random seed")
	fs.Parse(args)
	base, err := model.LoadConfig(*cfgPath)
	if err != nil {
		return err
	}

	tf, err := create(*tracksPath)
	if err != nil {
		return err
	}
	defer tf.Close()
	tw := csv.NewWriter(tf)
	header := []string{"ace_mamba", "possession"}
	for _, n := range trackNames {
		header = append(header, n+"_mean", n+"_sd")
	}
	if err := tw.Write(header); err != nil {
		return err
	}
	rf, err := create(*results)
	if err != nil {
		return err
	}
	defer rf.Close()
	rw, err := game.NewResultsCSV(rf, []string{"ace_mamba"}, []string{"ace_share", "ace_fg", "ace_mental"})
	if err != nil {
		return err
	}

	out := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintf(out, "%d runs x %d possessions, role mamba = (%.1f - ace)/4\n", *runs, *poss, base.TeamMamba)
	fmt.Fprintln(out, "ace mamba\tpts/game\tsd\tace share\tace FG%\tace mental (end)\t")
	for _, ms := range strings.Split(*mambas, ",") {
		cfg := base
		if cfg.AceMamba, err = strconv.ParseFloat(strings.TrimSpace(ms), 64); err != nil {
			return err
		}
		if err := cfg.Validate(); err != nil {
			return err
		}
		label := strconv.FormatFloat(cfg.AceMamba, 'f', -1, 64)
		tr := newTracker(*poss)
		rng := newRng(*seed)
		var sum, sumSq, aceAtt, aceMade, aceMental float64
		for i := 1; i <= *runs; i++ {
			team := model.NewTeam(cfg)
			tr.team = team
			g := newGame(team, rng, i, *poss)
			g.Recorder = tr
			r, err := g.Play()
			if err != nil {
				return err
			}
			ace := team.Players[model.Ace]
			p := float64(r.Points)
			sum, sumSq = sum+p, sumSq+p*p
			aceAtt, aceMade, aceMental = aceAtt+float64(ace.Attempts), aceMade+float64(ace.Made), aceMental+ace.Mental
			if err := rw.Record([]string{label}, i, r, float64(ace.Attempts)/float64(*poss),
				float64(ace.Made)/math.Max(1, float64(ace.Attempts)), ace.Mental); err != nil {
				return err
			}
		}
		if err := tr.write(tw, label, *runs); err != nil {
			return err
		}
		n := float64(*runs)
		mean := sum / n
		fmt.Fprintf(out, "%.2f\t%.2f\t%.2f\t%.3f\t%.3f\t%.3f\t\n", cfg.AceMamba, mean,
			math.Sqrt(max(sumSq/n-mean*mean, 0)), aceAtt/(n*float64(*poss)), aceMade/aceAtt, aceMental/n)
	}
	out.Flush()
	tw.Flush()
	fmt.Println("tracks:", *tracksPath, " per-game:", *results)
	return errors.Join(tw.Error(), rw.Flush())
}
