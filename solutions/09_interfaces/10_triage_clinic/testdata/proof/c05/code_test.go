package c05

import (
	"strings"
	"testing"
)

func TestARealGatewayWorks(t *testing.T) {
	sent = nil
	if err := NewReminders(&Gateway{Address: "sms.example.com"}).Remind("555-0101"); err != nil || len(sent) != 1 {
		t.Errorf("%v, sent %v", err, sent)
	}
}

func TestTheTrainingRoomPanics(t *testing.T) {
	defer func() {
		if err, ok := recover().(error); !ok || !strings.Contains(err.Error(), "nil pointer") {
			t.Errorf("Remind did not panic on a nil pointer: %v", err)
		}
	}()
	NewReminders(nil).Remind("555-0101")
}
