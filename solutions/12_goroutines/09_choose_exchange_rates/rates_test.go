package exchangerates

import (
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

// convert calls Convert in a goroutine of its own, because a Table may make it wait.
func convert(t *testing.T, table *Table, cents int64, from, to string) (int64, bool) {
	t.Helper()
	type answer struct {
		cents int64
		ok    bool
	}
	got := make(chan answer, 1)
	go func() {
		c, ok := table.Convert(cents, from, to)
		got <- answer{c, ok}
	}()
	select {
	case a := <-got:
		return a.cents, a.ok
	case <-time.After(3 * time.Second):
		t.Fatalf("Convert(%d, %s, %s) waited for 3 seconds while a list was coming in", cents, from, to)
		return 0, false
	}
}

func check(t *testing.T, when string, table *Table, cents int64, from, to string, want int64, wantOK bool) {
	t.Helper()
	if got, ok := convert(t, table, cents, from, to); got != want || ok != wantOK {
		t.Errorf("%s: Convert(%d, %s, %s) = %d, %t; want %d, %t", when, cents, from, to, got, ok, want, wantOK)
	}
}

func TestConvert(t *testing.T) {
	table := New(morning)
	check(t, "in the morning", table, 100, "GBP", "USD", 200, true)
	check(t, "in the morning", table, 101, "USD", "GBP", 50, true)
	check(t, "in the morning", table, 7, "USD", "USD", 7, true)
	check(t, "in the morning", table, 100, "USD", "XXX", 0, false)
	check(t, "in the morning", table, 100, "XXX", "USD", 0, false)
	table.Replace(maps.All(noon))
	check(t, "after the list of noon", table, 100, "GBP", "USD", 300, true)
	check(t, "after the list of noon, which has no DEM", table, 100, "DEM", "USD", 0, false)
}

func TestEmptyList(t *testing.T) {
	table := New(morning)
	table.Replace(maps.All(map[string]int64{}))
	check(t, "after a list without a single rate", table, 100, "GBP", "USD", 0, false)
}

func TestWhileTheListComesIn(t *testing.T) {
	table := New(morning)
	table.Replace(func(yield func(string, int64) bool) {
		for _, code := range []string{"USD", "JPY", "GBP"} {
			if !yield(code, noon[code]) {
				return
			}
			check(t, "the list of noon has come as far as "+code, table, 100, "GBP", "USD", 200, true)
			check(t, "the list of noon has come as far as "+code, table, 100, "DEM", "USD", 25, true)
		}
	})
	check(t, "after the list of noon", table, 100, "GBP", "USD", 300, true)
}

func TestCallersMap(t *testing.T) {
	mine := maps.Clone(morning)
	table := New(mine)
	mine["GBP"] = 1
	check(t, "somebody changed the map that New was given", table, 100, "GBP", "USD", 200, true)
	table.Replace(maps.All(noon))
	if mine["USD"] != morning["USD"] {
		t.Errorf("Replace changed the map that New was given: USD is %d, want %d", mine["USD"], morning["USD"])
	}
}

func TestManyCounters(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4))
	table := New(morning)
	stop := make(chan struct{})
	var banks, counters sync.WaitGroup
	for range 2 {
		banks.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				table.Replace(maps.All([]map[string]int64{noon, morning}[i%2]))
			}
		})
	}
	for range 4 {
		counters.Go(func() {
			for range 50_000 {
				if got, ok := table.Convert(100, "GBP", "USD"); !ok || got != 200 && got != 300 {
					t.Errorf("many lists come in: Convert(100, GBP, USD) = %d, %t; want 200 or 300, from one of the two lists", got, ok)
					return
				}
			}
		})
	}
	counters.Wait()
	close(stop)
	banks.Wait()
}
