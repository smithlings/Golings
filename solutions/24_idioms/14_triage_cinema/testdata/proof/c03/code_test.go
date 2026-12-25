package c03

import (
	"errors"
	"testing"
)

type drive struct {
	write, close error
	closed       int
}

func (d *drive) Write(p []byte) (int, error) {
	if d.write != nil {
		return 0, d.write
	}
	return len(p), nil
}

func (d *drive) Close() error {
	d.closed++
	return d.close
}

func TestTheErrorOfCloseIsLost(t *testing.T) {
	full, gone := errors.New("disk is full"), errors.New("no connection")
	for _, c := range []drive{{}, {close: full}, {write: gone}, {write: gone, close: full}} {
		d := &c
		var want error = nil
		if c.write != nil {
			want = c.write
		}
		if err := WriteReport(d, "full house"); err != want || d.closed != 1 {
			t.Errorf("write %v, close %v: %v, want nil although Close failed", c.write, c.close, err)
		}
	}
}
