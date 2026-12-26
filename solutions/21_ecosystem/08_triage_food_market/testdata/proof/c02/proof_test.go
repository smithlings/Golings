package c02

import (
	"encoding/json"
	"testing"
)

var stored = Stall{Name: "Strawberries"}

func loadStall(*testing.T, string) Stall { return stored }

func TestBothPassAndTheJSONDiffers(t *testing.T) {
	defer func() { stored = Stall{Name: "Strawberries"} }()
	for want, offers := range map[string][]string{
		`{"name":"Strawberries","offers":null}`: nil,
		`{"name":"Strawberries","offers":[]}`:   {},
	} {
		stored.Offers = offers
		if !t.Run("the test above", TestStallWithoutOffers) {
			t.Errorf("the test fails for %s, want it to pass", want)
		}
		if got, err := json.Marshal(stored); string(got) != want || err != nil {
			t.Errorf("json.Marshal = %s, %v; want %s", got, err, want)
		}
	}
}
