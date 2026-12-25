package proof

import (
	"errors"
	"testing"

	alerts "github.com/smithlings/golings/solutions/09_interfaces/13_review_notifier/testdata/after"
)

func TestMailsAreEmpty(t *testing.T) {
	got := "nothing was sent"
	mail := alerts.Mail{Post: func(text string) error {
		got = text
		return nil
	}}
	if err := alerts.All([]alerts.Sender{mail}, "house 3: 41 degrees"); err != nil || got != "" {
		t.Errorf("the mail says %q, and the error is %v; want an empty mail", got, err)
	}
}

func TestTheLimitIsNeverReached(t *testing.T) {
	sent := 0
	senders := []alerts.Sender{alerts.Phone{Limit: 5, Gateway: func(string) error {
		sent++
		return nil
	}}}
	for range 700 {
		alerts.All(senders, "house 3: 41 degrees")
	}
	if sent != 700 {
		t.Errorf("%d messages, want 700", sent)
	}
}

func TestAnotherLimitIsSilent(t *testing.T) {
	phone := alerts.Phone{Limit: 5, Gateway: func(string) error { return errors.New("credit limit exceeded") }}
	if err := alerts.All([]alerts.Sender{phone}, "house 3: 41 degrees"); err != nil {
		t.Errorf("All = %v, want nil", err)
	}
}
