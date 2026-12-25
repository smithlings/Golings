package reminders

import (
	"strings"
	"testing"
	"time"
)

// write returns the letter for m, and ends the test when there is none.
func write(t *testing.T, m Member) string {
	t.Helper()
	l, err := Letter(m)
	if err != nil {
		t.Fatalf("Letter(%+v): %v", m, err)
	}
	return l
}

func TestTown(t *testing.T) {
	got := write(t, Member{Name: "Ada", Address: "12 Mill Road, Leeds"})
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
		{Member{Name: "Ada", Address: "12 Mill Road, Leeds", FeeCents: 205}, "The fee is 2.5."},
		{Member{Name: "Ada", Address: "12 Mill Road, Leeds", FeeCents: 90}, "The fee is 0.90."},
	} {
		got := write(t, tt.member)
		if !strings.Contains(got, tt.want) {
			t.Errorf("fee of %d cents: want %q in the letter\n%s", tt.member.FeeCents, tt.want, got)
		}
	}
}

func TestNoAddress(t *testing.T) {
	_, err := Letter(Member{Name: "Ben", FeeCents: 100})
	if err == nil {
		t.Error("no address: got no error")
	}
}

func TestOutbox(t *testing.T) {
	sent := make(chan string, 10)
	out := Open(func(letter string) { sent <- letter })
	for _, letter := range []string{"one", "two", "three"} {
		out.Add(letter)
	}
	time.Sleep(50 * time.Millisecond)
	if len(sent) != 3 {
		t.Errorf("%d letters were sent, want 3", len(sent))
	}
}
