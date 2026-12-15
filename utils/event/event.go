// Package event defines the possession event log shared by all simulations,
// the Recorder interface simulations write to, and a CSV implementation.
package event

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
)

// Event is one transition of a possession, logged at the moment it completes.
// From and To are model state names (e.g. "PG", "SHOT3").
type Event struct {
	Team       string
	Game       int
	Period     int
	Time       float64 // elapsed offensive seconds
	Possession int     // possession id within the game
	Chain      int     // chain id within the game (an offensive rebound starts a new chain)
	From, To   string
	Made       int    // successful attempts (shots, free throws)
	Attempts   int    // attempts (1 per shot, 2 per shooting foul)
	Note       string // e.g. ShotClock
	Points     int
	Score      int // team score after the event
}

const (
	// Turnover is the To of a chain that ends by losing the ball.
	Turnover = "TO"
	// ShotClock is the Note of a shot clock violation.
	ShotClock = "shotclock"
)

// Recorder receives events from a simulation.
type Recorder interface {
	Record(Event) error
}

// RecorderFunc adapts a function to a Recorder.
type RecorderFunc func(Event) error

func (f RecorderFunc) Record(e Event) error { return f(e) }

// Multi sends every event to each recorder in order and stops at the first error.
type Multi []Recorder

func (m Multi) Record(e Event) error {
	for _, r := range m {
		if err := r.Record(e); err != nil {
			return err
		}
	}
	return nil
}

var header = []string{"team", "game", "period", "time", "possession", "chain", "from", "to",
	"made", "attempts", "note", "points", "score"}

// CSV writes events as CSV rows. Call Flush when done.
type CSV struct{ w *csv.Writer }

// NewCSV writes the header and returns the recorder.
func NewCSV(w io.Writer) (*CSV, error) {
	c := &CSV{w: csv.NewWriter(w)}
	return c, c.w.Write(header)
}

func (c *CSV) Record(e Event) error {
	return c.w.Write([]string{
		e.Team, strconv.Itoa(e.Game), strconv.Itoa(e.Period), strconv.FormatFloat(e.Time, 'f', 2, 64),
		strconv.Itoa(e.Possession), strconv.Itoa(e.Chain), e.From, e.To,
		strconv.Itoa(e.Made), strconv.Itoa(e.Attempts), e.Note, strconv.Itoa(e.Points), strconv.Itoa(e.Score),
	})
}

func (c *CSV) Flush() error {
	c.w.Flush()
	return c.w.Error()
}

// ReadCSV streams the events of a CSV log written by CSV into fn.
func ReadCSV(r io.Reader, fn func(Event) error) error {
	cr := csv.NewReader(r)
	cr.ReuseRecord = true
	row, err := cr.Read()
	if err != nil {
		return err
	}
	if !slices.Equal(row, header) {
		return fmt.Errorf("event: unexpected CSV header %v", row)
	}
	for {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		e, err := parse(row)
		if err != nil {
			return fmt.Errorf("event: bad row %v: %w", row, err)
		}
		if err := fn(e); err != nil {
			return err
		}
	}
}

func parse(row []string) (Event, error) {
	ints := make([]int, 0, 8)
	var errs []error
	for _, i := range []int{1, 2, 4, 5, 8, 9, 11, 12} {
		n, err := strconv.Atoi(row[i])
		ints = append(ints, n)
		errs = append(errs, err)
	}
	t, err := strconv.ParseFloat(row[3], 64)
	errs = append(errs, err)
	return Event{
		Team: row[0], Game: ints[0], Period: ints[1], Time: t, Possession: ints[2], Chain: ints[3],
		From: row[6], To: row[7], Made: ints[4], Attempts: ints[5], Note: row[10], Points: ints[6], Score: ints[7],
	}, errors.Join(errs...)
}
