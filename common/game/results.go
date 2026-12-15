package game

import (
	"encoding/csv"
	"io"
	"slices"
	"strconv"
)

// ResultsCSV writes one row per finished game, for distributions over many runs:
// label columns (e.g. team, parameter values), game, points, chains, then any
// model-specific metric columns.
type ResultsCSV struct {
	w      *csv.Writer
	labels int
	extra  int
}

// NewResultsCSV writes the header and returns the writer. Call Flush when done.
func NewResultsCSV(w io.Writer, labels, extra []string) (*ResultsCSV, error) {
	r := &ResultsCSV{w: csv.NewWriter(w), labels: len(labels), extra: len(extra)}
	return r, r.w.Write(slices.Concat(labels, []string{"game", "points", "chains"}, extra))
}

// Record writes one game. len(labels) and len(extra) must match the header.
func (r *ResultsCSV) Record(labels []string, game int, res Result, extra ...float64) error {
	if len(labels) != r.labels || len(extra) != r.extra {
		panic("game: ResultsCSV row does not match header")
	}
	row := slices.Concat(labels, []string{strconv.Itoa(game), strconv.Itoa(res.Points), strconv.Itoa(res.Chains)})
	for _, v := range extra {
		row = append(row, strconv.FormatFloat(v, 'f', 4, 64))
	}
	return r.w.Write(row)
}

func (r *ResultsCSV) Flush() error {
	r.w.Flush()
	return r.w.Error()
}
