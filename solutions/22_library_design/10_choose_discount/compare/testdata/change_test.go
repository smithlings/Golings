package discount

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	cart := Cart{500, 7, []Discount{Percent(10), Fixed(250), BuyGet(3)}}
	data, err := json.Marshal(cart)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var got Cart
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal(%s): %v", data, err)
	}
	if len(got.Discounts) != 3 {
		t.Fatalf("loaded %d discounts, want 3, from %s", len(got.Discounts), data)
	}
	if got.Total() != cart.Total() {
		t.Errorf("loaded cart totals %d, want %d, from %s", got.Total(), cart.Total(), data)
	}
}

func TestStoredFormat(t *testing.T) {
	// Carts saved by the old system already look like this.
	const stored = `{"unit":500,"qty":6,"discounts":[{"kind":"percent","n":10},{"kind":"buyget","n":3}]}`
	var cart Cart
	if err := json.Unmarshal([]byte(stored), &cart); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got := cart.Total(); got != 1700 {
		t.Errorf("Total() = %d, want 1700", got)
	}
	data, err := json.Marshal(Cart{500, 6, []Discount{Fixed(250)}})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	const want = `{"unit":500,"qty":6,"discounts":[{"kind":"fixed","n":250}]}`
	if string(data) != want {
		t.Errorf("Marshal = %s, want %s", data, want)
	}
}

func TestUnknownKind(t *testing.T) {
	const stored = `{"unit":500,"qty":6,"discounts":[{"kind":"half","n":1}]}`
	var cart Cart
	err := json.Unmarshal([]byte(stored), &cart)
	if err == nil || !strings.Contains(err.Error(), "half") {
		t.Errorf("Unmarshal of an unknown kind: err = %v, want an error naming %q", err, "half")
	}
}
