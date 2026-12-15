package sim

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/poteto0/basketball-math/malkov-team-offense/model"
)

var header = []string{"game", "period", "time", "team", "chain", "from", "to", "result", "points", "score_home", "score_away"}

// CSVWriter writes events as CSV rows.
type CSVWriter struct {
	w     *csv.Writer
	names [2]string
}

func NewCSVWriter(w io.Writer, home, away string) (*CSVWriter, error) {
	cw := &CSVWriter{w: csv.NewWriter(w), names: [2]string{home, away}}
	return cw, cw.w.Write(header)
}

func (c *CSVWriter) Write(e Event) error {
	return c.w.Write([]string{
		strconv.Itoa(e.Game), strconv.Itoa(e.Period), strconv.FormatFloat(e.Time, 'f', 2, 64),
		c.names[e.Team], strconv.Itoa(e.Chain), e.From.String(), e.To.String(), e.Result,
		strconv.Itoa(e.Points), strconv.Itoa(e.Score[0]), strconv.Itoa(e.Score[1]),
	})
}

func (c *CSVWriter) Flush() error {
	c.w.Flush()
	return c.w.Error()
}

// ReadCounters reads an event CSV and accumulates one Counter per team name.
// The returned slice keeps the order in which teams first appear.
func ReadCounters(r io.Reader) ([]string, map[string]*model.Counter, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != strings.Join(header, ",") {
		return nil, nil, fmt.Errorf("unexpected CSV header")
	}
	var order []string
	counters := map[string]*model.Counter{}
	type key struct{ game, chain string }
	chains := map[key][]model.State{}
	var keys []key
	var owner = map[key]string{}
	for _, row := range rows[1:] {
		from, err1 := model.ParseState(row[5])
		to, err2 := model.ParseState(row[6])
		if err1 != nil || err2 != nil {
			return nil, nil, fmt.Errorf("bad row %v", row)
		}
		team := row[3]
		if counters[team] == nil {
			counters[team] = &model.Counter{}
			order = append(order, team)
		}
		k := key{row[0], row[4]}
		if chains[k] == nil {
			keys = append(keys, k)
			owner[k] = team
			chains[k] = []model.State{from}
		}
		chains[k] = append(chains[k], to)
		if from.IsPlayer() {
			recordShot(counters[team], from.Player(), to, row[7])
		}
	}
	for _, k := range keys {
		counters[owner[k]].Chain(chains[k])
	}
	return order, counters, nil
}

func recordShot(c *model.Counter, player int, o model.State, result string) {
	switch o {
	case model.Shot2, model.Shot3:
		made := 0.0
		if result == "made" {
			made = 1
		}
		c.Shot(player, o, made, 1)
	case model.Foul:
		var made float64
		if _, err := fmt.Sscanf(result, "%v/2", &made); err == nil {
			c.Shot(player, o, made, 2)
		}
	}
}
