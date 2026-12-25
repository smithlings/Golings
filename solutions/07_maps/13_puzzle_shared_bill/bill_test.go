package sharedbill

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

// houses are the groups that all bills are tried with.
var houses = []map[string]int{
	{"Ada": 1},
	{"Ada": 1, "Ben": 1, "Cleo": 1},
	{"Ada": 5, "Ben": 5, "Cleo": 4},
	{"Ada": 5, "Ben": 5, "Cleo": 5, "Dan": 5, "Eva": 7},
	{"Ada": 7, "Ben": 1, "Cleo": 1, "Dan": 1, "Eva": 1, "Finn": 1, "Gus": 1},
	{"Ada": 0, "Ben": 2, "Cleo": 3, "Dan": 0},
	{"Ada": 1, "Ben": 2, "Cleo": 3, "Dan": 4, "Eva": 5, "Finn": 6, "Gus": 7},
	{"Ada": 9000, "Ben": 1, "Cleo": 1, "Dan": 997},
	{"Ada": 734, "Ben": 11, "Cleo": 693},
	{"Ada": 3001, "Ben": 3002, "Cleo": 3003},
}

// each splits many bills for every house and calls check until it finds something wrong.
func each(t *testing.T, bills []int64, check func(cents int64, nights map[string]int, parts map[string]int64) string) {
	t.Helper()
	for _, nights := range houses {
		for _, cents := range bills {
			before := maps.Clone(nights)
			parts, err := Split(cents, nights)
			if err != nil {
				t.Fatalf("Split(%d, %v) returned the error %v", cents, nights, err)
			}
			if !maps.Equal(nights, before) {
				t.Fatalf("Split(%d, %v) changed the nights to %v", cents, before, nights)
			}
			if len(parts) != len(nights) {
				t.Fatalf("Split(%d, %v) = %v, want a part for each of %d people", cents, nights, parts, len(nights))
			}
			if problem := check(cents, nights, parts); problem != "" {
				t.Errorf("Split(%d, %v) = %v: %s", cents, nights, parts, problem)
				break
			}
		}
	}
}

func bills() []int64 {
	all := []int64{1000, 10_000, 12_345, 99_999, 258_295_717, 987_654_321, 999_999_999}
	for cents := range int64(400) {
		all = append(all, cents)
	}
	return all
}

func addsUp(cents int64, _ map[string]int, parts map[string]int64) string {
	var sum int64
	for _, part := range parts {
		sum += part
	}
	if sum != cents {
		return fmt.Sprintf("together that is %d, want %d", sum, cents)
	}
	return ""
}

func lessThanACent(cents int64, nights map[string]int, parts map[string]int64) string {
	var total int64
	for _, n := range nights {
		total += int64(n)
	}
	for name, n := range nights {
		// off is how far the part is from the exact one, times total, so that it is a whole number.
		if off := parts[name]*total - cents*int64(n); off <= -total || off >= total {
			return fmt.Sprintf("the exact part of %s is %.2f cents", name, float64(cents)*float64(n)/float64(total))
		}
		if n == 0 && parts[name] != 0 {
			return fmt.Sprintf("%s did not stay for a night", name)
		}
	}
	return ""
}

func longerIsNotLess(cents int64, nights map[string]int, parts map[string]int64) string {
	for long := range nights {
		for short := range nights {
			if nights[long] > nights[short] && (cents > 0 && parts[long] < parts[short] || cents < 0 && parts[long] > parts[short]) {
				return fmt.Sprintf("%s stayed for %d nights, and %s only for %d", long, nights[long], short, nights[short])
			}
		}
	}
	return ""
}

func TestNoCentIsMissing(t *testing.T) { each(t, bills(), addsUp) }

func TestLessThanACentOff(t *testing.T) { each(t, bills(), lessThanACent) }

func TestLongerIsNotLess(t *testing.T) { each(t, bills(), longerIsNotLess) }

func sameAnswer(t *testing.T, cents int64) {
	t.Helper()
	for _, nights := range houses {
		first, _ := Split(cents, nights)
		for range 50 {
			if again, _ := Split(cents, maps.Clone(nights)); !maps.Equal(first, again) {
				t.Fatalf("Split(%d, %v) returned %v, and then %v", cents, nights, first, again)
			}
		}
	}
}

func TestSameAnswer(t *testing.T) { sameAnswer(t, 1001) }

func TestMoneyBack(t *testing.T) {
	back := bills()
	for i := range back {
		back[i] = -back[i]
	}
	for _, check := range []func(int64, map[string]int, map[string]int64) string{addsUp, lessThanACent, longerIsNotLess} {
		each(t, back, check)
	}
	sameAnswer(t, -1001)
}

func TestNothingToSplit(t *testing.T) {
	for _, nights := range []map[string]int{nil, {}, {"Ada": 0, "Ben": 0}, {"Ada": -1, "Ben": 3}, {"Ada": 0, "Ben": -2}, {"Ada": 2, "Ben": -2}} {
		if parts, err := Split(1000, nights); err == nil {
			t.Errorf("Split(1000, %v) = %v and no error, want an error", nights, parts)
		}
	}
	names := slices.Sorted(maps.Keys(houses[2]))
	if parts, err := Split(0, houses[2]); err != nil || parts[names[0]] != 0 {
		t.Errorf("Split(0, %v) = %v, %v; want 0 for everybody and no error", houses[2], parts, err)
	}
}
