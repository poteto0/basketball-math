// Command mamba simulates the mamba-mentality shot selection model.
//
//	mamba play  -config configs/sample.json -events out/events.csv -state out/state.csv
//	mamba sweep -config configs/sample.json -games 2000 -out out/sweep.csv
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
			strconv.FormatFloat(p.Mental, 'f', 4, 64), strconv.FormatFloat(p.Accuracy, 'f', 4, 64),
			strconv.Itoa(p.Made), strconv.Itoa(p.Attempts)})
		if err != nil {
			return err
		}
	}
	return nil
}

func play(args []string) error {
	fs := flag.NewFlagSet("play", flag.ExitOnError)
	cfgPath := fs.String("config", "configs/sample.json", "model config")
	poss := fs.Int("possessions", 100, "possessions")
	events := fs.String("events", "out/events.csv", "event log CSV")
	state := fs.String("state", "out/state.csv", "player state CSV (after every shot)")
	seed := fs.Uint64("seed", 1, "random seed")
	fs.Parse(args)
	cfg, err := model.LoadConfig(*cfgPath)
	if err != nil {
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
	if err := ev.Flush(); err != nil {
		return err
	}
	st.w.Flush()
	if err := st.w.Error(); err != nil {
		return err
	}
	fmt.Printf("%d points in %d possessions\n", r.Points, *poss)
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "player\tmamba\tFGM/FGA\tFG%\tmental\taccuracy\t")
	for i, p := range team.Players {
		fmt.Fprintf(tw, "P%d\t%.2f\t%d/%d\t%.3f\t%.3f\t%.3f\t\n", i+1, p.Mamba, p.Made, p.Attempts,
			float64(p.Made)/math.Max(1, float64(p.Attempts)), p.Mental, p.Accuracy)
	}
	tw.Flush()
	fmt.Printf("logs: %s, %s\n", *events, *state)
	return nil
}

func sweep(args []string) error {
	fs := flag.NewFlagSet("sweep", flag.ExitOnError)
	cfgPath := fs.String("config", "configs/sample.json", "model config (mamba_mental and mamba_num are swept)")
	games := fs.Int("games", 2000, "games per grid point")
	poss := fs.Int("possessions", 100, "possessions per game")
	nums := fs.String("num", "1,2", "comma separated mamba_num values")
	steps := fs.Int("steps", 10, "mamba_mental grid: 0, 1/steps, ..., 1")
	out := fs.String("out", "out/sweep.csv", "summary CSV (one row per grid point)")
	results := fs.String("results", "out/sweep_games.csv", "per-game results CSV (for distributions)")
	seed := fs.Uint64("seed", 1, "random seed")
	fs.Parse(args)
	base, err := model.LoadConfig(*cfgPath)
	if err != nil {
		return err
	}
	f, err := create(*out)
	if err != nil {
		return err
	}
	defer f.Close()
	rf, err := create(*results)
	if err != nil {
		return err
	}
	defer rf.Close()
	rw, err := game.NewResultsCSV(rf, []string{"mamba_num", "mamba_mental"}, []string{"ace_share", "ace_fg"})
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.Write([]string{"mamba_num", "mamba_mental", "points_mean", "points_sd", "ace_share", "ace_fg", "fallback_share"})
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "num\tmamba\tpts/game\tsd\tace share\tace FG%\tfallback\t")
	for _, ns := range strings.Split(*nums, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(ns))
		if err != nil {
			return err
		}
		for k := 0; k <= *steps; k++ {
			cfg := base
			cfg.MambaNum, cfg.MambaMental = n, float64(k)/float64(*steps)
			if err := cfg.Validate(); err != nil {
				return err
			}
			rng := newRng(*seed)
			var sum, sumSq, aceAtt, aceMade, playerAtt float64
			for i := 1; i <= *games; i++ {
				team := model.NewTeam(cfg)
				r, err := newGame(team, rng, i, *poss).Play()
				if err != nil {
					return err
				}
				p := float64(r.Points)
				sum, sumSq = sum+p, sumSq+p*p
				var gAtt, gMade float64
				for j, pl := range team.Players {
					playerAtt += float64(pl.Attempts)
					if j < n {
						gAtt += float64(pl.Attempts)
						gMade += float64(pl.Made)
					}
				}
				aceAtt, aceMade = aceAtt+gAtt, aceMade+gMade
				labels := []string{strconv.Itoa(n), strconv.FormatFloat(cfg.MambaMental, 'f', 3, 64)}
				if err := rw.Record(labels, i, r, gAtt/float64(*poss), gMade/math.Max(gAtt, 1)); err != nil {
					return err
				}
			}
			g, total := float64(*games), float64(*games**poss)
			mean := sum / g
			row := []float64{mean, math.Sqrt(max(sumSq/g-mean*mean, 0)), aceAtt / total,
				aceMade / math.Max(aceAtt, 1), 1 - playerAtt/total}
			rec := []string{strconv.Itoa(n), strconv.FormatFloat(cfg.MambaMental, 'f', 3, 64)}
			for _, v := range row {
				rec = append(rec, strconv.FormatFloat(v, 'f', 4, 64))
			}
			w.Write(rec)
			fmt.Fprintf(tw, "%d\t%.2f\t%.2f\t%.2f\t%.3f\t%.3f\t%.3f\t\n", n, cfg.MambaMental, row[0], row[1], row[2], row[3], row[4])
		}
	}
	tw.Flush()
	w.Flush()
	fmt.Println("sweep:", *out, "per-game:", *results)
	return errors.Join(w.Error(), rw.Flush())
}
