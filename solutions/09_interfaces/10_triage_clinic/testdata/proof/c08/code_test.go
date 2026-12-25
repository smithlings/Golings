package c08

import (
	"io"
	"testing"
)

// monitor hands over one reading per Read and nothing else, so io.Copy uses
// its own buffer.
type monitor struct{ readings []string }

func (m *monitor) Read(p []byte) (int, error) {
	if len(m.readings) == 0 {
		return 0, io.EOF
	}
	n := copy(p, m.readings[0])
	m.readings = m.readings[1:]
	return n, nil
}

func TestKeepsEachReading(t *testing.T) {
	var r Recorder
	if _, err := io.Copy(&r, &monitor{[]string{"120/80", "141/95", "99/61"}}); err != nil {
		t.Fatal(err)
	}
	if len(r.Readings) != 3 {
		t.Fatalf("%d readings", len(r.Readings))
	}
	for i, want := range []string{"120/80", "141/95", "99/61"} {
		if got := r.Readings[i]; got != want {
			t.Errorf("reading %d = %q, want %q", i+1, got, want)
		}
	}
}
