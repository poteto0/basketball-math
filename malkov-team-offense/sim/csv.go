package sim

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/poteto0/basketball-math/malkov-team-offense/model"
)

var (
	header = []string{"game", "period", "time", "side", "team", "chain", "from", "to",
		"made", "attempts", "note", "points", "score_home", "score_away"}
	sides = [2]string{"home", "away"}
)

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
		sides[e.Team], c.names[e.Team], strconv.Itoa(e.Chain), e.From.String(), e.To.String(),
		strconv.Itoa(e.Made), strconv.Itoa(e.Attempts), e.Note,
		strconv.Itoa(e.Points), strconv.Itoa(e.Score[0]), strconv.Itoa(e.Score[1]),
	})
}

func (c *CSVWriter) Flush() error {
	c.w.Flush()
	return c.w.Error()
}

// ReadCounters streams an event CSV into one Counter per team name.
// The returned slice keeps the order in which teams first appear.
func ReadCounters(r io.Reader) ([]string, map[string]*model.Counter, error) {
	cr := csv.NewReader(r)
	cr.ReuseRecord = true
	row, err := cr.Read()
	if err != nil || !slices.Equal(row, header) {
		return nil, nil, fmt.Errorf("unexpected CSV header: %v", err)
	}
	var order []string
	counters := map[string]*model.Counter{}
	for {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return order, counters, nil
		}
		if err != nil {
			return nil, nil, err
		}
		from, err1 := model.ParseState(row[6])
		to, err2 := model.ParseState(row[7])
		made, err3 := strconv.Atoi(row[8])
		att, err4 := strconv.Atoi(row[9])
		if err := errors.Join(err1, err2, err3, err4); err != nil {
			return nil, nil, fmt.Errorf("bad row %v: %w", row, err)
		}
		team := row[4]
		c := counters[team]
		if c == nil {
			c = &model.Counter{}
			counters[team] = c
			order = append(order, team)
		}
		c.Step(from, to)
		if att > 0 {
			c.Shot(from.Player(), to, made, att)
		}
	}
}
