package reloadsettings

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

var (
	winter = Prices{Hour: 200, Day: 2000}
	summer = Prices{Hour: 500, Day: 5000}
)

type hours int64

func (h hours) Hours() int64 { return int64(h) }

func TestFee(t *testing.T) {
	tariff := New(winter)
	for _, tt := range []struct {
		hours hours
		want  int64
	}{{0, 0}, {1, 200}, {10, 2000}, {11, 2000}} {
		if got := tariff.Fee(tt.hours); got != tt.want {
			t.Errorf("%d hours: Fee = %d, want %d", tt.hours, got, tt.want)
		}
	}
	tariff.Update(summer)
	if got := tariff.Fee(hours(3)); got != 1500 {
		t.Errorf("3 hours after the Update: Fee = %d, want 1500", got)
	}
}

// slowGate runs meanwhile before it answers.
type slowGate struct {
	hours     int64
	meanwhile func()
}

func (g slowGate) Hours() int64 {
	g.meanwhile()
	return g.hours
}

// The office changes the prices while the gate is still counting the hours.
func TestUpdateInBetween(t *testing.T) {
	for _, tt := range []struct {
		before, after Prices
		hours         int64
	}{{winter, summer, 15}, {summer, winter, 6}, {winter, summer, 6}, {summer, winter, 15}} {
		tariff := New(tt.before)
		blocked := false
		got := tariff.Fee(slowGate{tt.hours, func() {
			done := make(chan bool)
			go func() {
				tariff.Update(tt.after)
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				blocked = true
			}
		}})
		if blocked {
			t.Fatal("a gate was counting, and Update had to wait for it")
		}
		first, second := New(tt.before).Fee(hours(tt.hours)), New(tt.after).Fee(hours(tt.hours))
		if got != first && got != second {
			t.Errorf("%d hours, and the prices changed from %+v to %+v in between: Fee = %d, want %d or %d", tt.hours, tt.before, tt.after, got, first, second)
		}
	}
}

func TestManyGates(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(4)) // also on a computer with one processor
	tariff := New(winter)
	closed := make(chan struct{})
	var open, offices sync.WaitGroup
	open.Add(2)
	for range 2 {
		offices.Go(func() {
			open.Done()
			for i := 0; ; i++ {
				select {
				case <-closed:
					return
				default:
					tariff.Update([]Prices{winter, summer}[i%2])
				}
			}
		})
	}
	open.Wait()
	var gates sync.WaitGroup
	for range 8 {
		gates.Go(func() {
			for range 50_000 {
				if got := tariff.Fee(hours(15)); got != 2000 && got != 5000 {
					t.Errorf("15 hours: Fee = %d, want 2000 or 5000", got)
					return
				}
			}
		})
	}
	gates.Wait()
	close(closed)
	offices.Wait()
}

func TestAllocations(t *testing.T) {
	tariff := New(winter)
	var gate Gate = hours(4)
	if got := testing.AllocsPerRun(100, func() { tariff.Fee(gate) }); got > 0 {
		t.Errorf("Fee makes %v allocations, want 0", got)
	}
}

// Compare your version with one that uses a lock:
//
//	go test -bench=Fee -cpu=1,2,4 ./exercises/12_goroutines/08_reload_settings
func BenchmarkFee(b *testing.B) {
	tariff := New(winter)
	b.RunParallel(func(pb *testing.PB) {
		var gate Gate = hours(4)
		for pb.Next() {
			tariff.Fee(gate)
		}
	})
}
