package alerts

import (
	"errors"
	"testing"
)

// fake remembers what it was asked to send.
type fake struct {
	err error
	got []string
}

func (f *fake) Send(text string) error {
	f.got = append(f.got, text)
	return f.err
}

func TestAllGoesOnAfterAnError(t *testing.T) {
	broken, good := &fake{err: errors.New("no connection")}, &fake{}
	err := All([]Sender{broken, good}, "house 3: 41 degrees")
	if !errors.Is(err, broken.err) {
		t.Errorf("All = %v, want %v", err, broken.err)
	}
	if len(good.got) != 1 || good.got[0] != "house 3: 41 degrees" {
		t.Errorf("the second sender got %q, want the alert", good.got)
	}
}
