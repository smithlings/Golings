package graphqlcost

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// storeWithShortLists has at most two entries in each list, so a query that should have been
// refused does no harm. calls counts the questions to it.
func storeWithShortLists(calls *atomic.Int64) *Store {
	trails := func(first int) []Trail {
		calls.Add(1)
		var list []Trail
		for i := range min(first, 2) {
			list = append(list, Trail{ID: i, Name: fmt.Sprintf("Trail %d", i), Next: i + 1})
		}
		return list
	}
	return &Store{
		Trail: func(_ context.Context, id int) (Trail, error) {
			calls.Add(1)
			return Trail{ID: id, Name: fmt.Sprintf("Trail %d", id), Next: id + 1}, nil
		},
		Trails: func(_ context.Context, first int) ([]Trail, error) { return trails(first), nil },
		PastOf: func(_ context.Context, _, first int) ([]Trail, error) { return trails(first), nil },
		HutsOf: func(_ context.Context, trail, first int) ([]Hut, error) {
			calls.Add(1)
			var list []Hut
			for i := range min(first, 2) {
				list = append(list, Hut{ID: i, Name: fmt.Sprintf("Hut %d on trail %d", i, trail)})
			}
			return list, nil
		},
	}
}

// countIsStuck is true once a query got no answer. Its goroutine cannot be stopped and keeps a
// processor busy, so the tests after it are skipped.
var countIsStuck bool

func askServer(t *testing.T, query string, vars map[string]any) (*httptest.ResponseRecorder, int64) {
	t.Helper()
	if countIsStuck {
		t.Skip("an earlier query still keeps the server busy")
	}
	body, err := json.Marshal(map[string]any{"query": query, "variables": vars})
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int64
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { // uses no t, because it may still run when the test is over
		defer close(done)
		Handler(storeWithShortLists(&calls)).ServeHTTP(rec, httptest.NewRequest("POST", "/graphql", strings.NewReader(string(body))))
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second): // a count that stops needs some milliseconds
		countIsStuck = true
		t.Fatalf("%s\nkeeps the server busy, still without an answer after 5s\n"+
			"tooExpensive has to stop as soon as the cost is above Limit, and to count what stands inside a field once, not again for each row.\n"+
			"The tests after this one are skipped, because the count keeps running", startOf(query))
	}
	return rec, calls.Load()
}

// startOf is the start of a text that may be very long.
func startOf(text string) string {
	if len(text) > 160 {
		return text[:160] + "..."
	}
	return strings.TrimSpace(text)
}

func wantRefused(t *testing.T, query string, vars map[string]any, cost string) {
	t.Helper()
	rec, calls := askServer(t, query, vars)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "too expensive") {
		t.Errorf("%s\ncosts %s, and the answer was %d %s\nwant 400 and \"too expensive\"", startOf(query), cost, rec.Code, startOf(rec.Body.String()))
	}
	if calls != 0 {
		t.Errorf("%s\ncosts %s, and the Store was asked %d times, want 0", startOf(query), cost, calls)
	}
}

func wantAnswered(t *testing.T, query string, vars map[string]any, cost string) string {
	t.Helper()
	rec, _ := askServer(t, query, vars)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"errors"`) {
		t.Errorf("%s\ncosts %s, and the answer was %d %s\nwant 200 and the data", startOf(query), cost, rec.Code, startOf(rec.Body.String()))
	}
	return rec.Body.String()
}

func TestCheapQueryIsAnswered(t *testing.T) {
	got := wantAnswered(t, `{ trail(id: 7) { name huts(first: 2) { name } } }`, nil, "1 + 1 + 1 + 2 = 5")
	want := `{"data":{"trail":{"name":"Trail 7","huts":[{"name":"Hut 0 on trail 7"},{"name":"Hut 1 on trail 7"}]}}}`
	if strings.TrimSpace(got) != want {
		t.Errorf("the answer is\n%s\nwant\n%s", got, want)
	}
}

func TestShortQueryForManyRows(t *testing.T) {
	wantRefused(t, `{ trails(first: 5000) { huts(first: 5000) { name } } }`, nil, "1 + 5000 + 25000000")
	wantRefused(t, `{ trails(first: 40) { huts(first: 40) { name } } }`, nil, "1 + 40 + 1600 = 1641")
}

func TestExactlyTheLimit(t *testing.T) {
	wantAnswered(t, `{ trails(first: 999) { name } }`, nil, "1 + 999 = 1000")
	wantRefused(t, `{ trails(first: 1000) { name } }`, nil, "1 + 1000 = 1001")
	// The list itself is needed once for each row of the list around it.
	wantAnswered(t, `{ trails(first: 9) { huts(first: 110) { name } } }`, nil, "1 + 9 + 990 = 1000")
	wantRefused(t, `{ trails(first: 10) { huts(first: 99) { name } } }`, nil, "1 + 10 + 990 = 1001")
}

func TestDeepQueryCanBeCheap(t *testing.T) {
	query := "{ trail(id: 1) { " + strings.Repeat("next { ", 98) + "name" + strings.Repeat(" }", 98) + " } }"
	if got := wantAnswered(t, query, nil, "1 + 98 + 1 = 100"); !strings.Contains(got, "Trail 99") {
		t.Errorf("the answer has no Trail 99: %s", startOf(got))
	}
}

func TestFragments(t *testing.T) {
	const card = ` fragment Card on Trail { huts(first: 30) { trails(first: 30) { name } } }`
	wantRefused(t, `{ trail(id: 1) { ... on Trail { huts(first: 1000) { ... { name } } } } }`, nil, "1 + 1 + 1000 = 1002")
	wantAnswered(t, `{ trail(id: 1) { ...Card } }`+card, nil, "1 + 1 + 30 + 900 = 932")
	wantRefused(t, `{ trails(first: 2) { ...Card } }`+card, nil, "1 + 2 + 60 + 1800 = 1863")
	wantRefused(t, `{ a: trail(id: 1) { ...Card } b: trail(id: 2) { ...Card } }`+card, nil, "2 times 932 = 1864")
}

func TestAliases(t *testing.T) {
	wantRefused(t, `{ t: trails(first: 40) { h: huts(first: 40) { n: name } } }`, nil, "1 + 40 + 1600 = 1641")
	many := func(n int) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, " t%d: trail(id: %d) { huts(first: 8) { name } }", i, i)
		}
		return "{" + b.String() + " }"
	}
	wantAnswered(t, many(100), nil, "100 times 10 = 1000")
	wantRefused(t, many(101), nil, "101 times 10 = 1010")
}

func TestVariables(t *testing.T) {
	const query = `query($n: Int!) { trails(first: $n) { huts(first: $n) { name } } }`
	wantAnswered(t, query, map[string]any{"n": 30}, "1 + 30 + 900 = 931 with n = 30")
	wantRefused(t, query, map[string]any{"n": 40}, "1 + 40 + 1600 = 1641 with n = 40")
	wantRefused(t, `query($n: Int! = 5000) { trails(first: $n) { name } }`, nil, "1 + 5000 with the n that the query brings itself")
}

// The cost of this query does not fit in an int. In a sum it comes out as a number below 0.
func TestCostTooBigForAnInt(t *testing.T) {
	query := "{ " + strings.Repeat("trails(first: 549) { huts(first: 549) { ", 3) + "trails(first: 549) { name }" + strings.Repeat(" } }", 3) + " }"
	wantRefused(t, query, nil, "more than 549 to the power of 7, about 15000000000000000000")
}

func TestSmallTextWithEndlessFields(t *testing.T) {
	const levels = 60
	var b strings.Builder
	b.WriteString("{ trail(id: 1) { ...F0 } }\n")
	for i := range levels {
		fmt.Fprintf(&b, "fragment F%d on Trail { a: next { ...F%d } b: next { ...F%d } }\n", i, i+1, i+1)
	}
	fmt.Fprintf(&b, "fragment F%d on Trail { name }\n", levels)

	wantRefused(t, b.String(), nil, "more than 1000000000000000000")
}
