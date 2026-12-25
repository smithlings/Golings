package reminders

import (
	"errors"
	"strings"
	"testing"
)

func TestTown(t *testing.T) {
	got, err := Letter(Member{Name: "Ada", Address: "12 Mill Road, Leeds"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "Ada\n12 Mill Road\nLeeds\n") {
		t.Errorf("the letter begins wrong:\n%s", got)
	}
}

func TestFee(t *testing.T) {
	for _, tt := range []struct {
		member Member
		want   string
	}{
		{Member{Name: "Ada", Address: "12 Mill Road, Leeds", FeeCents: 1250}, "The fee is 12.50."},
		{Member{Name: "Ada", Address: "12 Mill Road, Leeds", FeeCents: 205}, "The fee is 2.05."},
	} {
		got, err := Letter(tt.member)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, tt.want) {
			t.Errorf("fee of %d cents: want %q in the letter\n%s", tt.member.FeeCents, tt.want, got)
		}
	}
}

func TestNoAddress(t *testing.T) {
	_, err := Letter(Member{Name: "Ben", FeeCents: 100})
	if !errors.Is(err, ErrNoAddress) {
		t.Errorf("no address: got the error %v, want ErrNoAddress", err)
	}
}

func TestOutbox(t *testing.T) {
	sent := make(chan string, 10)
	out := Open(func(letter string) { sent <- letter })
	for _, letter := range []string{"one", "two", "three"} {
		out.Add(letter)
	}
	out.Close()
	if len(sent) != 3 {
		t.Errorf("%d letters were sent, want 3", len(sent))
	}
}
