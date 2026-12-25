package proof

import (
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	reminders "github.com/smithlings/golings/solutions/14_testing/12_review_test_changes/testdata/after"
)

func TestTheFeeIsWrong(t *testing.T) {
	got, err := reminders.Letter(reminders.Member{Name: "Ada", Address: "12 Mill Road, Leeds", FeeCents: 205})
	if err != nil || !strings.Contains(got, "The fee is 2.5.") {
		t.Errorf("Letter = %q, %v; want the wrong fee 2.5 in it", got, err)
	}
}

func TestNobodyPhonesBen(t *testing.T) {
	_, err := reminders.Letter(reminders.Member{Name: "Ben", FeeCents: 100})
	if err == nil || errors.Is(err, reminders.ErrNoAddress) {
		t.Errorf("got %v, want an error that is not ErrNoAddress", err)
	}
}

// Each letter takes 40 ms, as on a busy machine.
func TestFiftyMillisecondsAreNotEnough(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sent := make(chan string, 10)
		out := reminders.Open(func(letter string) {
			time.Sleep(40 * time.Millisecond)
			sent <- letter
		})
		for _, letter := range []string{"one", "two", "three"} {
			out.Add(letter)
		}
		time.Sleep(50 * time.Millisecond)
		if len(sent) != 1 {
			t.Errorf("after 50 ms %d letters were sent, want only 1", len(sent))
		}
		out.Close()
		if len(sent) != 3 {
			t.Errorf("after Close %d letters were sent, want 3", len(sent))
		}
	})
}

func TestTheOtherFeesAreRight(t *testing.T) {
	for cents, want := range map[int]string{1250: "The fee is 12.50.", 90: "The fee is 0.90.", 5: "The fee is 0.5."} {
		got, err := reminders.Letter(reminders.Member{Name: "Ada", Address: "12 Mill Road, Leeds", FeeCents: cents})
		if err != nil || !strings.Contains(got, want) {
			t.Errorf("Letter = %q, %v; want %q in it", got, err, want)
		}
	}
}
