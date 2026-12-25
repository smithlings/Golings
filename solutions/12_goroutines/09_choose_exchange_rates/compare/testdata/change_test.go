package exchangerates

import (
	"fmt"
	"maps"
	"runtime"
	"sync"
	"testing"
	"time"
)

var (
	morning = map[string]int64{"USD": 2000, "GBP": 4000, "JPY": 10, "DEM": 500}
	noon    = map[string]int64{"USD": 3000, "GBP": 9000, "JPY": 10}
)

func check(t *testing.T, when string, table *Table, cents int64, from, to string, want int64, wantOK bool) {
	t.Helper()
	if got, ok := table.Convert(cents, from, to); got != want || ok != wantOK {
		t.Errorf("%s: Convert(%d, %s, %s) = %d, %t; want %d, %t", when, cents, from, to, got, ok, want, wantOK)
	}
}

// soon fails when f waits for something.
func soon(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("%s waited for 3 seconds while somebody read the page", what)
	}
}

func TestSet(t *testing.T) {
	table := New(morning)
	table.Set("GBP", 6000)
	table.Set("EUR", 2000)
	check(t, "after two calls of Set", table, 100, "GBP", "USD", 300, true)
	check(t, "after two calls of Set", table, 100, "EUR", "USD", 100, true)
	table.Replace(maps.All(noon))
	check(t, "after the list of noon, which has no EUR", table, 100, "EUR", "USD", 0, false)
}

func TestPageOfOneMoment(t *testing.T) {
	table := New(morning)
	seen := map[string]int64{}
	for code, rate := range table.All() {
		seen[code] = rate
		soon(t, "Set", func() { table.Set("GBP", 1); table.Set("USD", 1); table.Set(code+"2", 1) })
		soon(t, "Convert", func() { table.Convert(100, "GBP", "USD") })
		soon(t, "Replace", func() { table.Replace(maps.All(noon)) })
	}
	if !maps.Equal(seen, morning) {
		t.Errorf("the rates changed while the page was written: it has %v, want %v", seen, morning)
	}
}

func TestNoSetGetsLost(t *testing.T) {
	table := New(morning)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 200 {
				table.Set(fmt.Sprint(g, "/", i), 200)
			}
		})
	}
	wg.Wait()
	if got, want := len(maps.Collect(table.All())), len(morning)+8*200; got != want {
		t.Errorf("8 clerks set 200 new rates each: the page has %d rates, want %d", got, want)
	}
}

func TestNoListGetsLost(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	for range 3000 {
		table := New(morning)
		var wg sync.WaitGroup
		wg.Go(func() { table.Set("EUR", 1) })
		wg.Go(func() { table.Replace(maps.All(noon)) })
		wg.Wait()
		if got, _ := table.Convert(100, "GBP", "USD"); got != 300 {
			t.Fatalf("Set and the list of noon came at the same time: Convert(100, GBP, USD) = %d, want 300, from the new list", got)
		}
	}
}

func TestCost(t *testing.T) {
	rates := map[string]int64{}
	for i := range 170 {
		rates[fmt.Sprintf("C%02d", i)] = 100
	}
	table := New(rates)
	bytes := func(f func()) uint64 {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		for range 100 {
			f()
		}
		runtime.ReadMemStats(&after)
		return (after.TotalAlloc - before.TotalAlloc) / 100
	}
	t.Logf("170 rates: %d bytes for each All, %d for each Set", bytes(func() { table.All() }), bytes(func() { table.Set("C07", 200) }))
}
