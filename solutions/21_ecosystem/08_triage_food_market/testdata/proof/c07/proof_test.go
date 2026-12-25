package c07

import (
	"strings"
	"testing"
)

func TestTheTaxiComesAgain(t *testing.T) {
	var orders strings.Builder
	bot := NewBot(&orders)
	for _, message := range []string{"order milk", "order --urgent eggs", "order flour"} {
		if err := bot(message); err != nil {
			t.Fatal(err)
		}
	}
	if want := "milk, urgent: false\neggs, urgent: true\nflour, urgent: true\n"; orders.String() != want {
		t.Errorf("the orders are %q, want %q", orders.String(), want)
	}
}
