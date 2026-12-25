package alerts

import (
	"errors"
	"strings"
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

func (f *fake) MaxLength() int { return 500 }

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

func TestPhone(t *testing.T) {
	var got string
	phone := Phone{Limit: 5, Gateway: func(text string) error {
		got = text
		return nil
	}}
	if err := All([]Sender{phone}, strings.Repeat("ü", 200)); err != nil {
		t.Fatal(err)
	}
	if want := strings.Repeat("ü", 160); got != want {
		t.Errorf("the phone got %q, want %q", got, want)
	}
}
