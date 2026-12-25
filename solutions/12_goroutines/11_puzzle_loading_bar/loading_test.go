package loadingbar

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// bar notes each drawing, and what is wrong with it.
type bar struct {
	mu       sync.Mutex
	drawn    []int
	drawing  bool
	problems []string
	total    int
	ready    *atomic.Int64  // how many files are ready, if the test counts them
	pause    func(done int) // what happens during the drawing
}

func (b *bar) problem(format string, args ...any) {
	if len(b.problems) < 3 {
		b.problems = append(b.problems, fmt.Sprintf(format, args...))
	}
}

func (b *bar) show(done, total int) {
	b.mu.Lock()
	if b.drawing {
		b.problem("show(%d, %d) was called while the bar was still being drawn", done, total)
	}
	if n := len(b.drawn); n > 0 && done < b.drawn[n-1] {
		b.problem("the bar went from %d back to %d", b.drawn[n-1], done)
	}
	if total != b.total {
		b.problem("show(%d, %d), but there are %d files", done, total, b.total)
	}
	if b.ready != nil && int64(done) > b.ready.Load() {
		b.problem("show(%d, %d), but only %d files were ready", done, total, b.ready.Load())
	}
	b.drawing = true
	b.drawn = append(b.drawn, done)
	b.mu.Unlock()

	if b.pause != nil {
		b.pause(done)
	}

	b.mu.Lock()
	b.drawing = false
	b.mu.Unlock()
}

// check reports what is wrong when LoadAll has returned.
func (b *bar) check(t *testing.T) {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, p := range b.problems {
		t.Error(p)
	}
	if b.drawing {
		t.Error("LoadAll returned while the bar was still being drawn")
	}
	if n := len(b.drawn); n == 0 {
		t.Errorf("LoadAll returned, and the bar for %d files was never drawn", b.total)
	} else if b.drawn[n-1] != b.total {
		t.Errorf("LoadAll returned, and the bar stands at %d of %d", b.drawn[n-1], b.total)
	}
}

func names(n int) []string {
	files := make([]string, n)
	for i := range files {
		files[i] = fmt.Sprintf("map%d", i+1)
	}
	return files
}

// within fails when what does not end in time.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan bool)
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("%s: LoadAll has not returned after 3 seconds", what)
	}
}

func TestEachFileOnce(t *testing.T) {
	var mu sync.Mutex
	var loaded []string
	b := &bar{total: 5}
	within(t, "five files", func() {
		if err := LoadAll(names(5), func(file string) error {
			mu.Lock()
			defer mu.Unlock()
			loaded = append(loaded, file)
			return nil
		}, b.show); err != nil {
			t.Errorf("LoadAll = %v, want nil", err)
		}
	})
	slices.Sort(loaded)
	if !slices.Equal(loaded, names(5)) {
		t.Errorf("loaded %v, want %v", loaded, names(5))
	}
	b.check(t)
}

func TestAllStartAtOnce(t *testing.T) {
	var started atomic.Int64
	all := make(chan bool)
	b := &bar{total: 50}
	within(t, "50 files that wait for each other", func() {
		LoadAll(names(50), func(string) error {
			if started.Add(1) == 50 {
				close(all)
			}
			select {
			case <-all:
			case <-time.After(300 * time.Millisecond):
				t.Error("a file was started, and 300 ms later not all of the others had started")
			}
			return nil
		}, b.show)
	})
	b.check(t)
}

// TestSlowBar has a bar that takes long for its first drawing. Meanwhile other files get ready.
func TestSlowBar(t *testing.T) {
	first := make(chan bool)
	var once sync.Once
	b := &bar{total: 6, pause: func(int) {
		once.Do(func() {
			close(first)
			time.Sleep(50 * time.Millisecond)
		})
	}}
	within(t, "a slow bar", func() {
		LoadAll(names(6), func(file string) error {
			if file != "map1" {
				<-first // the bar has begun to draw map1
			}
			return nil
		}, b.show)
	})
	b.check(t)
}

// TestFilesDoNotWaitForTheBar has a first drawing that ends only when all files are ready.
func TestFilesDoNotWaitForTheBar(t *testing.T) {
	var ready atomic.Int64
	all := make(chan bool)
	var once sync.Once
	b := &bar{total: 6, ready: &ready, pause: func(int) {
		once.Do(func() {
			select {
			case <-all:
			case <-time.After(300 * time.Millisecond):
				t.Errorf("the first drawing took 300 ms, and in this time only %d of 6 files got ready", ready.Load())
			}
		})
	}}
	within(t, "a bar that is slower than the files", func() {
		LoadAll(names(6), func(string) error {
			if ready.Add(1) == 6 {
				close(all)
			}
			return nil
		}, b.show)
	})
	b.check(t)
}

// TestMovesDuringTheLoading runs in a synctest bubble, where the clock is exact.
func TestMovesDuringTheLoading(t *testing.T) {
	within(t, "one short and one long file", func() {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			var moved time.Duration
			b := &bar{total: 2, pause: func(done int) {
				if done > 0 && moved == 0 {
					moved = time.Since(start)
				}
			}}
			LoadAll(names(2), func(file string) error {
				if file == "map1" {
					time.Sleep(10 * time.Millisecond)
				} else {
					time.Sleep(10 * time.Second)
				}
				return nil
			}, b.show)
			b.check(t)
			if moved > 50*time.Millisecond {
				t.Errorf("map1 was ready after 10ms and map2 after 10s, and the bar moved for the first time after %v", moved)
			}
		})
	})
}

// TestReadyDuringADrawing has a second file that gets ready while the bar is drawn for the first
// one. The third one gets ready only when the bar has shown the second.
func TestReadyDuringADrawing(t *testing.T) {
	first, second, two := make(chan bool), make(chan bool), make(chan bool)
	var one, both sync.Once
	b := &bar{total: 3, pause: func(done int) {
		if done == 1 {
			one.Do(func() {
				close(first)
				<-second
				time.Sleep(20 * time.Millisecond) // map2 has time to be counted
			})
		}
		if done == 2 {
			both.Do(func() { close(two) })
		}
	}}
	within(t, "three files", func() {
		LoadAll(names(3), func(file string) error {
			switch file {
			case "map2":
				<-first // the bar has begun to draw map1
				close(second)
			case "map3":
				select {
				case <-two:
				case <-time.After(time.Second):
					t.Error("map2 got ready while the bar was drawn for map1, map3 still loads, and after a second the bar does not show 2 of 3")
				}
			}
			return nil
		}, b.show)
	})
	b.check(t)
}

func TestErrors(t *testing.T) {
	errDisk, errSize := errors.New("disk"), errors.New("size")
	b := &bar{total: 5}
	within(t, "two files with errors", func() {
		err := LoadAll(names(5), func(file string) error {
			switch file {
			case "map2":
				return errDisk
			case "map5":
				return fmt.Errorf("map5: %w", errSize)
			}
			return nil
		}, b.show)
		if !errors.Is(err, errDisk) || !errors.Is(err, errSize) {
			t.Errorf("LoadAll = %v, want an error with both %v and %v in it", err, errDisk, errSize)
		}
	})
	b.check(t)
}

func TestNoFiles(t *testing.T) {
	within(t, "no files", func() {
		err := LoadAll(nil, func(string) error { return nil }, func(done, total int) {
			t.Errorf("show(%d, %d) without any files", done, total)
		})
		if err != nil {
			t.Errorf("LoadAll without files = %v, want nil", err)
		}
	})
}

// TestManyTimes starts the program again and again, because two files are ready at the same moment only sometimes.
func TestManyTimes(t *testing.T) {
	for range 400 {
		var ready atomic.Int64
		b := &bar{total: 50, ready: &ready}
		within(t, "50 files", func() {
			LoadAll(names(50), func(string) error {
				ready.Add(1)
				return nil
			}, b.show)
		})
		if b.check(t); t.Failed() {
			return
		}
	}
}
