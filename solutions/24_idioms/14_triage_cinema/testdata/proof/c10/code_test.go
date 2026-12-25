package c10

import (
	"encoding/json"
	"testing"
)

func TestOneCentIsMissing(t *testing.T) {
	for text, want := range map[string]int{"8.70": 869, "8.50": 850, "9.00": 900, "12.25": 1225} {
		var ticket Ticket
		if err := json.Unmarshal([]byte(`{"film":"Dune","euros":`+text+`}`), &ticket); err != nil {
			t.Fatal(err)
		}
		if got := ticket.Cents(); got != want {
			t.Errorf("%s: %d cents, want %d", text, got, want)
		}
	}
}
