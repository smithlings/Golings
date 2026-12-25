package listutil

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func encode(t *testing.T, v any) string {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestFilter(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	cases := []struct {
		name string
		in   []int
		want string
	}{
		{"some match", []int{1, 2, 3, 4}, "[2,4]"},
		{"none match", []int{1, 3, 5}, "[]"},
		{"empty input", []int{}, "[]"},
		{"nil input", nil, "[]"},
	}
	for _, c := range cases {
		if got := encode(t, Filter(c.in, even)); got != c.want {
			t.Errorf("%s: Filter encodes as %s, want %s", c.name, got, c.want)
		}
	}

	long := func(s string) bool { return len(s) > 3 }
	if got := encode(t, Filter([]string{"go", "vet"}, long)); got != "[]" {
		t.Errorf("Filter of strings encodes as %s, want []", got)
	}
	if got := encode(t, Filter([]string{"go", "gopher"}, long)); got != `["gopher"]` {
		t.Errorf("Filter of strings encodes as %s, want [\"gopher\"]", got)
	}
}

func TestMap(t *testing.T) {
	if got := encode(t, Map([]int{1, 2}, strconv.Itoa)); got != `["1","2"]` {
		t.Errorf("Map encodes as %s, want [\"1\",\"2\"]", got)
	}
	if got := encode(t, Map(nil, strings.ToUpper)); got != "[]" {
		t.Errorf("Map of nil encodes as %s, want []", got)
	}
}
