package lasterror

import (
	"errors"
	"strings"
	"testing"
)

var (
	errUnplugged = errors.New("cable is unplugged")
	errTimeout   = errors.New("no answer after 5 seconds")
	errUnknown   = errors.New("no such name")
)

// office returns an ask function for three addresses, and a list of the addresses it
// was asked for. An address without an error answers.
func office(cable, wireless, old error) (func(string) error, *[]string) {
	var asked []string
	return func(address string) error {
		asked = append(asked, address)
		switch address {
		case "cable":
			return cable
		case "wireless":
			return wireless
		}
		return old
	}, &asked
}

var all = []string{"cable", "wireless", "old"}

func TestOneAnswers(t *testing.T) {
	for _, tt := range []struct {
		name                 string
		cable, wireless, old error
		want, asked          string
	}{
		{"the first", nil, errTimeout, errUnknown, "cable", "cable"},
		{"the second", errUnplugged, nil, errUnknown, "wireless", "cable wireless"},
		{"the last", errUnplugged, errTimeout, nil, "old", "cable wireless old"},
	} {
		ask, asked := office(tt.cable, tt.wireless, tt.old)
		got, err := Reach(all, ask)
		if got != tt.want || err != nil {
			t.Errorf("%s answers: Reach = %q, %v; want %q and no error", tt.name, got, err, tt.want)
		}
		if got := strings.Join(*asked, " "); got != tt.asked {
			t.Errorf("%s answers: Reach asked %s; want %s", tt.name, got, tt.asked)
		}
	}
}

func TestNobodyAnswers(t *testing.T) {
	ask, asked := office(errUnplugged, errTimeout, errUnknown)
	got, err := Reach(all, ask)
	if got != "" || err == nil {
		t.Errorf("nobody answers: Reach = %q, %v; want no address and an error", got, err)
	} else if !errors.Is(err, errUnknown) {
		t.Errorf("nobody answers: the error is %q; want one that errors.Is matches with %q, from the last address", err, errUnknown)
	} else if errors.Is(err, ErrNoAddress) {
		t.Errorf("nobody answers: errors.Is finds ErrNoAddress in the error %q, but the printer has three addresses", err)
	}
	if len(*asked) != 3 {
		t.Errorf("nobody answers: Reach asked %v; want all three addresses", *asked)
	}

	ask, _ = office(errUnplugged, nil, nil)
	if got, err := Reach([]string{"cable"}, ask); got != "" || !errors.Is(err, errUnplugged) {
		t.Errorf("only the cable, unplugged: Reach = %q, %v; want no address and %q", got, err, errUnplugged)
	}
}

func TestNoAddress(t *testing.T) {
	ask, _ := office(nil, nil, nil)
	for _, none := range [][]string{nil, {}} {
		if got, err := Reach(none, ask); got != "" || !errors.Is(err, ErrNoAddress) {
			t.Errorf("no address: Reach(%#v) = %q, %v; want no address and ErrNoAddress", none, got, err)
		}
	}
}
