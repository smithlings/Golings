package lanes

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// long is far more than any of this takes. Only a job that never comes needs it.
const long = 5 * time.Second

// within stops the test if f does not return.
func within(t *testing.T, f func(), problem string) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(long):
		t.Fatal(problem)
	}
}

func TestEveryJobRunsOnce(t *testing.T) {
	l := New(3)
	var ran [200]atomic.Int32
	within(t, func() {
		for i := range ran {
			l.Add(fmt.Sprint("customer ", i%7), func() { ran[i].Add(1) })
		}
		l.Wait()
	}, "200 short jobs were added, and Add or Wait did not return")
	for i := range ran {
		if n := ran[i].Load(); n != 1 {
			t.Fatalf("Wait returned, and job %d had run %d times, want once", i, n)
		}
	}
}

func TestLimit(t *testing.T) {
	const limit = 8
	l := New(limit)
	var running, most atomic.Int32
	job := func() {
		n := running.Add(1)
		defer running.Add(-1)
		for old := most.Load(); n > old && !most.CompareAndSwap(old, n); old = most.Load() {
		}
		time.Sleep(2 * time.Millisecond)
	}
	within(t, func() {
		for i := range 100 {
			l.Add(fmt.Sprint("customer ", i), job)
		}
		l.Wait()
	}, "100 customers had a job each, and Add or Wait did not return")
	if n := most.Load(); n > limit {
		t.Errorf("%d jobs ran at the same time, want at most %d", n, limit)
	}

	// The limit also holds for the second and third job of a customer, and for jobs
	// that are added by a job.
	most.Store(0)
	within(t, func() {
		for i := range 80 {
			l.Add(fmt.Sprint("customer ", i%16), func() {
				job()
				l.Add(fmt.Sprint("customer ", i%5), job)
			})
		}
		l.Wait()
	}, "16 customers had 5 jobs each, each job added one more, and Add or Wait did not return")
	if n := most.Load(); n > limit {
		t.Errorf("16 customers had 5 jobs each, each job added one more, and %d jobs ran at the same time, want at most %d", n, limit)
	}

	// Now each job waits for the others, so all of them have to be running.
	var all sync.WaitGroup
	all.Add(limit)
	within(t, func() {
		for i := range limit {
			l.Add(fmt.Sprint("customer ", i), func() { all.Done(); all.Wait() })
		}
		l.Wait()
	}, "8 customers had a job each, the limit was 8, and the jobs did not run at the same time")
}

func TestOneCustomerInOrder(t *testing.T) {
	l := New(4)
	const customers, jobs = 3, 300
	var running [customers]atomic.Int32
	var together atomic.Bool
	var mu sync.Mutex
	var order [customers][]int
	within(t, func() {
		for n := range jobs {
			for c := range customers {
				l.Add(fmt.Sprint("customer ", c), func() {
					if running[c].Add(1) > 1 {
						together.Store(true)
					}
					runtime.Gosched()
					mu.Lock()
					order[c] = append(order[c], n)
					mu.Unlock()
					running[c].Add(-1)
				})
			}
		}
		l.Wait()
	}, "3 customers had 300 short jobs each, and Add or Wait did not return")
	if together.Load() {
		t.Error("two jobs of the same customer ran at the same time")
	}
	for c := range order {
		if !slices.IsSorted(order[c]) {
			i := 1
			for order[c][i] > order[c][i-1] {
				i++
			}
			t.Errorf("customer %d: job %d ran after job %d, want the order in which they were added", c, order[c][i], order[c][i-1])
		}
	}
}

func TestNobodyWaitsWithoutNeed(t *testing.T) {
	l := New(2)
	release, started := make(chan struct{}), make(chan struct{})
	var done atomic.Bool
	var early atomic.Int32
	l.Add("Ada", func() { close(started); <-release; done.Store(true) })
	within(t, func() { <-started }, "one job was added, and it did not start")
	within(t, func() {
		for range 5000 {
			l.Add("Ada", func() {
				if !done.Load() {
					early.Add(1)
				}
			})
		}
	}, "a job of Ada was running, and Add did not return for her next 5000")

	var others sync.WaitGroup
	others.Add(20)
	within(t, func() {
		for i := range 20 {
			l.Add(fmt.Sprint("customer ", i), others.Done)
		}
		others.Wait()
	}, "the limit was 2, one long job of Ada was running, more of hers were waiting, and some jobs of 20 other customers did not run")
	close(release)
	within(t, l.Wait, "all jobs could finish, and Wait did not return")
	if n := early.Load(); n > 0 {
		t.Errorf("a job of Ada was running, and %d of her next jobs did not wait for it", n)
	}
}

func TestManyCustomersWait(t *testing.T) {
	l := New(1)
	release := make(chan struct{})
	l.Add("Ada", func() { <-release })
	within(t, func() {
		for i := range 20_000 {
			l.Add(fmt.Sprint("customer ", i), func() {})
		}
	}, "one job was running, the limit was 1, and Add did not return for a job of each of 20000 other customers")
	close(release)
	within(t, l.Wait, "all jobs could finish, and Wait did not return")
}

func TestAddFromWithinAJob(t *testing.T) {
	l := New(1)
	var mu sync.Mutex
	var order []string
	step := func(name string) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, name)
	}
	l.Add("Ada", func() {
		step("turn the picture")
		l.Add("Ada", func() { step("print") })
		l.Add("Bob", func() {})
		time.Sleep(10 * time.Millisecond) // time for a job that starts too early
		step("save")
	})
	within(t, l.Wait, "a job added two more jobs, and Wait did not return")
	if want := []string{"turn the picture", "save", "print"}; !slices.Equal(order, want) {
		t.Errorf("a job added another one for the same customer: the steps were %q, want %q", order, want)
	}
}

func TestNothingIsLeft(t *testing.T) {
	for _, busy := range []bool{false, true} {
		const customers, limit = 20_000, 8
		goroutines, memory := runtime.NumGoroutine(), heap()
		l := New(limit)
		when, release := "all jobs are done", make(chan struct{})
		if busy {
			when = "one job of Ada still runs"
			l.Add("Ada", func() { <-release })
		}
		for i := 0; i < customers; i += 100 {
			var batch sync.WaitGroup
			batch.Add(100)
			within(t, func() {
				for k := range 100 {
					// Names of 1 KB, so that a forgotten customer shows.
					l.Add(fmt.Sprintf("%01000d", i+k), batch.Done)
				}
				batch.Wait()
			}, "100 customers had a short job each, and some of the jobs did not run")
		}
		// Up to limit goroutines may stay, if they work for everybody.
		for end := time.Now().Add(long); runtime.NumGoroutine() > goroutines+limit && time.Now().Before(end); {
			time.Sleep(time.Millisecond)
		}
		if n := runtime.NumGoroutine() - goroutines; n > limit {
			t.Errorf("%d customers came and went, %s, and there are %d goroutines more than before, want at most %d", customers, when, n, limit)
		}
		if mb := (heap() - memory) >> 20; mb > 5 {
			t.Errorf("%d customers came and went, %s, and Lanes still holds %d MB", customers, when, mb)
		}
		close(release)
		within(t, l.Wait, "all jobs could finish, and Wait did not return")
	}
}

func heap() int64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}

func TestAddFromManyGoroutines(t *testing.T) {
	l := New(4)
	var ran atomic.Int32
	var adding sync.WaitGroup
	for range 8 {
		adding.Go(func() {
			for i := range 2000 {
				l.Add(strings.Repeat("x", i%3), func() { ran.Add(1) })
			}
		})
	}
	within(t, func() {
		adding.Wait()
		l.Wait()
	}, "8 goroutines added 2000 short jobs each, and Add or Wait did not return")
	if n := ran.Load(); n != 16000 {
		t.Errorf("8 goroutines added 2000 jobs each, and %d ran, want 16000", n)
	}
}

// Each job is added at the moment in which the customer's one before it ends.
func TestAddWhenTheLastJobEnds(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(max(4, runtime.GOMAXPROCS(0))))
	l := New(4)
	var all sync.WaitGroup
	for c := range 4 {
		all.Go(func() {
			for range 5000 {
				done := make(chan struct{})
				l.Add(fmt.Sprint("customer ", c), func() { close(done) })
				<-done
			}
		})
	}
	within(t, all.Wait, "4 customers added their next job at the moment in which the one before it ended, and one of these jobs never ran")
	within(t, l.Wait, "all jobs had run, and Wait did not return")
}
