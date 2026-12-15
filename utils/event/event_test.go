package event

import (
	"bytes"
	"testing"
)

func TestCSVRoundTrip(t *testing.T) {
	in := []Event{
		{Team: "A", Game: 1, Period: 1, Time: 7, Possession: 1, Chain: 1, From: "IN", To: "PG"},
		{Team: "A", Game: 1, Period: 1, Time: 12.5, Possession: 1, Chain: 1, From: "PG", To: "SHOT3",
			Made: 1, Attempts: 1, Points: 3, Score: 3},
		{Team: "A", Game: 1, Period: 2, Time: 40, Possession: 2, Chain: 2, From: "PG", To: Turnover,
			Note: ShotClock, Score: 3},
	}
	var buf bytes.Buffer
	c, err := NewCSV(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range in {
		if err := c.Record(e); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Flush(); err != nil {
		t.Fatal(err)
	}
	var out []Event
	if err := ReadCSV(&buf, func(e Event) error { out = append(out, e); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(out) != len(in) {
		t.Fatalf("read %d events, wrote %d", len(out), len(in))
	}
	for i := range in {
		if out[i] != in[i] {
			t.Errorf("event %d: got %+v, want %+v", i, out[i], in[i])
		}
	}
}
