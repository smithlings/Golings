package proof

import (
	"fmt"
	"testing"

	after "github.com/smithlings/golings/solutions/28_latest_stdlib/08_review_new_json/testdata/after"
	before "github.com/smithlings/golings/solutions/28_latest_stdlib/08_review_new_json/testdata/before"
)

func TestPlantsThatNobodyCountsAreSoldOut(t *testing.T) {
	old, _ := before.List([]before.Plant{{Name: "Ivy", Cents: 390, Pots: []string{"9 cm"}}})
	now, _ := after.List([]after.Plant{{Name: "Ivy", Cents: 390, Pots: []string{"9 cm"}}})
	if want := `[{"name":"Ivy","cents":390,"pots":["9 cm"]}]`; string(old) != want {
		t.Errorf("before: %s, want %s", old, want)
	}
	if want := `[{"name":"Ivy","cents":390,"pots":["9 cm"],"left":0}]`; string(now) != want {
		t.Errorf("after: %s, want %s", now, want)
	}
}

func TestTheVersionChangesByItself(t *testing.T) {
	cents := map[string]int{}
	for i := range 40 {
		cents[fmt.Sprintf("plant %d", i)] = 100 * i
	}
	versions := func(version func(map[string]int) (string, error)) int {
		seen := map[string]bool{}
		for range 50 {
			v, err := version(cents)
			if err != nil {
				t.Fatal(err)
			}
			seen[v] = true
		}
		return len(seen)
	}
	if n := versions(before.Version); n != 1 {
		t.Errorf("before: %d versions of the same prices, want 1", n)
	}
	if n := versions(after.Version); n < 2 {
		t.Errorf("after: %d version of the same prices, want several", n)
	}
}

func TestFortyBecomeOne(t *testing.T) {
	data := []byte(`{"plant":"Ivy","Count":40}`)
	if o, err := before.ReadOrder(data); o.Count != 40 || err != nil {
		t.Errorf("before: %v, %v, want a count of 40", o, err)
	}
	if o, err := after.ReadOrder(data); o.Count != 1 || err != nil {
		t.Errorf("after: %v, %v, want a count of 1 and no error", o, err)
	}
}

// No pots and no Latin name look the same as before.
func TestPotsAndLatinAreTheSame(t *testing.T) {
	old, _ := before.List([]before.Plant{{Name: "Bonsai", Cents: 4500, Left: 2}})
	now, _ := after.List([]after.Plant{{Name: "Bonsai", Cents: 4500, Left: 2}})
	if want := `[{"name":"Bonsai","cents":4500,"pots":[],"left":2}]`; string(old) != want || string(now) != want {
		t.Errorf("before %s, after %s, want %s", old, now, want)
	}
}

func TestOtherOrdersAreTheSame(t *testing.T) {
	for _, data := range []string{`{"plant":"Ivy"}`, `{"plant":"Ivy","count":3}`, `{"count":3}`, `{"plant":"Ivy","count":"3"}`, `{`} {
		old, oldErr := before.ReadOrder([]byte(data))
		now, nowErr := after.ReadOrder([]byte(data))
		if old != before.Order(now) || (oldErr == nil) != (nowErr == nil) {
			t.Errorf("%s: before %v, %v, after %v, %v", data, old, oldErr, now, nowErr)
		}
	}
}
