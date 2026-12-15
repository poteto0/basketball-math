// Command malkov analyzes and simulates Markov-chain team offenses.
//
//	malkov analyze  -teams configs/teams.json [-json out/analysis.json]
//	malkov simulate -teams configs/teams.json -games 2000 -possessions 100 -log 1 -events out/events.csv
//	malkov estimate -events out/events.csv [-alpha 1]
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/poteto0/basketball-math/common/event"
	"github.com/poteto0/basketball-math/common/game"
	"github.com/poteto0/basketball-math/malkov-team-offense/model"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmds := map[string]func([]string) error{"analyze": analyze, "simulate": simulate, "estimate": estimate}
	run, ok := cmds[os.Args[1]]
	if !ok {
		usage()
	}
	if err := run(os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: malkov {analyze|simulate|estimate} [flags]")
	os.Exit(2)
}

func analyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	path := fs.String("teams", "configs/teams.json", "team definitions")
	out := fs.String("json", "", "write analyses as JSON to this file")
	fs.Parse(args)
	teams, err := model.LoadTeams(*path)
	if err != nil {
		return err
	}
	var all []*model.Analysis
	for _, t := range teams {
		a, err := t.Analyze()
		if err != nil {
			return err
		}
		printAnalysis(os.Stdout, a)
		all = append(all, a)
	}
	if *out == "" {
		return nil
	}
	return writeJSON(*out, all)
}

func simulate(args []string) error {
	fs := flag.NewFlagSet("simulate", flag.ExitOnError)
	path := fs.String("teams", "configs/teams.json", "team definitions (each simulated on its own)")
	games := fs.Int("games", 1000, "number of games per team")
	poss := fs.Int("possessions", 100, "possessions per game")
	logN := fs.Int("log", 1, "number of games per team written to the event log")
	events := fs.String("events", "out/events.csv", "event log CSV")
	results := fs.String("results", "out/games.csv", "per-game results CSV (for distributions)")
	seed := fs.Uint64("seed", 1, "random seed")
	fs.Parse(args)
	teams, err := model.LoadTeams(*path)
	if err != nil {
		return err
	}
	f, err := create(*events)
	if err != nil {
		return err
	}
	defer f.Close()
	w, err := event.NewCSV(f)
	if err != nil {
		return err
	}
	rf, err := create(*results)
	if err != nil {
		return err
	}
	defer rf.Close()
	rw, err := game.NewResultsCSV(rf, []string{"team"}, nil)
	if err != nil {
		return err
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "%d games x %d possessions\nteam\tpts/game\tsd\tpts/100poss\tchains/poss\tpts/chain (sim)\tEPP (theory)\n", *games, *poss)
	for _, team := range teams {
		a, err := team.Analyze()
		if err != nil {
			return err
		}
		rng := rand.New(rand.NewPCG(*seed, *seed^0x9e3779b97f4a7c15))
		var sum, sumSq, chains float64
		for i := 1; i <= *games; i++ {
			g := &game.Game[model.State]{Team: team.Name, Offense: team, Rules: game.NBA,
				Rng: rng, ID: i, Possessions: *poss}
			if i <= *logN {
				g.Recorder = w
			}
			r, err := g.Play()
			if err != nil {
				return err
			}
			if err := rw.Record([]string{team.Name}, i, r); err != nil {
				return err
			}
			p := float64(r.Points)
			sum, sumSq, chains = sum+p, sumSq+p*p, chains+float64(r.Chains)
		}
		n := float64(*games)
		mean := sum / n
		fmt.Fprintf(tw, "%s\t%.1f\t%.1f\t%.1f\t%.3f\t%.3f\t%.3f\n", team.Name, mean,
			math.Sqrt(max(sumSq/n-mean*mean, 0)), 100*mean/float64(*poss), chains/n/float64(*poss), sum/chains, a.EPP)
	}
	tw.Flush()
	fmt.Printf("event log (%d games per team): %s\nper-game results: %s\n", min(*logN, *games), *events, *results)
	return errors.Join(w.Flush(), rw.Flush())
}

func estimate(args []string) error {
	fs := flag.NewFlagSet("estimate", flag.ExitOnError)
	events := fs.String("events", "out/events.csv", "event log CSV")
	alpha := fs.Float64("alpha", 1, "Dirichlet smoothing pseudo-count")
	fs.Parse(args)
	f, err := os.Open(*events)
	if err != nil {
		return err
	}
	defer f.Close()
	order, counters, err := model.CountLog(f)
	if err != nil {
		return err
	}
	for _, name := range order {
		t, err := counters[name].Estimate(name, *alpha)
		if err != nil {
			return err
		}
		fmt.Printf("== %s: estimated transition matrix ==\n", name)
		printMatrix(os.Stdout, t)
		a, err := t.Analyze()
		if err != nil {
			return err
		}
		printAnalysis(os.Stdout, a)
	}
	return nil
}

func printMatrix(w io.Writer, t *model.Team) {
	tw := tabwriter.NewWriter(w, 0, 0, 1, ' ', tabwriter.AlignRight)
	fmt.Fprint(tw, "\t")
	for s := model.PG; s < model.NumStates; s++ {
		fmt.Fprintf(tw, "%s\t", s)
	}
	fmt.Fprintln(tw)
	for s := model.State(0); s < model.Shot2; s++ {
		fmt.Fprintf(tw, "%s\t", s)
		for to := model.PG; to < model.NumStates; to++ {
			fmt.Fprintf(tw, "%.3f\t", t.P[s][to])
		}
		fmt.Fprintln(tw)
	}
	tw.Flush()
}

func printAnalysis(w io.Writer, a *model.Analysis) {
	fmt.Fprintf(w, "== %s ==\n", a.Team)
	fmt.Fprintf(w, "EPP %.3f  passes/chain %.2f  team entropy %.3f bits  clustering %.3f  uphill %.1f%%\n",
		a.EPP, a.Passes, a.TeamEntropy, a.Clustering, 100*a.Uphill)
	fmt.Fprint(w, "outcomes:")
	for _, o := range model.Outcomes {
		fmt.Fprintf(w, "  %s %.3f", o, a.Outcome[o.String()])
	}
	fmt.Fprintln(w)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "player\tvisits\tflow\tshot share\tpts/att\tin\tout\tentropy\tclust\t")
	for _, p := range a.Players {
		fmt.Fprintf(tw, "%s\t%.3f\t%.3f\t%.3f\t%.3f\t%.3f\t%.3f\t%.3f\t%.3f\t\n", p.Name, p.Visits,
			p.FlowCentrality, p.ShotShare, p.Efficiency, p.InDegree, p.OutDegree, p.Entropy, p.Clustering)
	}
	tw.Flush()
	fmt.Fprintln(w)
}

func create(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return os.Create(path)
}

func writeJSON(path string, v any) error {
	f, err := create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
