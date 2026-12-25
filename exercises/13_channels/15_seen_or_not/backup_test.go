package seenornot

import (
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

var files = []string{"timetable.txt", "letters.txt", "marks.txt", "menu.txt"}

func copied(disk, file string) error { return nil }

func has40(disk string) int { return 40 }

func TestSummary(t *testing.T) {
	var got []string
	b := Start("E:", files, func(disk, file string) error {
		got = append(got, disk+file)
		return nil
	}, has40)
	if line, want := b.Summary(), "4 files copied, 40 GB free"; line != want {
		t.Errorf("Summary = %q, want %q", line, want)
	}
	if want := []string{"E:timetable.txt", "E:letters.txt", "E:marks.txt", "E:menu.txt"}; !slices.Equal(got, want) {
		t.Errorf("copyFile was called for %q, want %q", got, want)
	}

	again := make(chan string, 1)
	go func() { again <- b.Summary() }()
	select {
	case line := <-again:
		if want := "4 files copied, 40 GB free"; line != want {
			t.Errorf("a second Summary = %q, want %q", line, want)
		}
	case <-time.After(3 * time.Second):
		t.Error("a second Summary has not returned after 3 seconds")
	}
}

// TestScreen asks at moments that have nothing to do with the copying, as the office does. So
// the race detector sees each read and each write without an order that the test has made.
func TestScreen(t *testing.T) {
	b := Start("E:", files, copied, has40)
	for range 3 {
		if got := b.Current(); got != "" && !slices.Contains(files, got) {
			t.Errorf("Current = %q, which is none of the files", got)
		}
		if got := b.Problem(); got != "" {
			t.Errorf("Problem = %q, but there was none", got)
		}
	}
	b.Summary()
}

// TestCurrent asks while each file is being copied.
func TestCurrent(t *testing.T) {
	var b *Backup
	started := make(chan struct{})
	b = Start("E:", files, func(disk, file string) error {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			return errors.New("Start has not returned after 3 seconds")
		}
		current := make(chan string, 1)
		go func() { current <- b.Current() }()
		select {
		case got := <-current:
			if got != file {
				t.Errorf("while %s was being copied, Current = %q", file, got)
			}
			return nil
		case <-time.After(3 * time.Second):
			return errors.New("Current has not returned after 3 seconds, while this file was being copied")
		}
	}, has40)
	close(started)
	b.Summary()
	if got := b.Problem(); got != "" {
		t.Error(got)
	}
}

// TestSlowDisk runs in a synctest bubble, where an hour costs no time. The disk needs that long
// to say how much is free. The clock stands still while a goroutine waits for a sync.Mutex, so
// nobody may hold one during that hour if another goroutine needs it.
func TestSlowDisk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		defer time.Sleep(2 * time.Hour) // the disk answers before the bubble ends
		b := Start("E:", files, copied, func(string) int {
			time.Sleep(time.Hour)
			return 40
		})
		if got, want := b.Summary(), "4 files copied, 40 GB free"; got != want {
			t.Errorf("the disk needed an hour to say that 40 GB are free, and Summary = %q, want %q", got, want)
		}
	})
}

func TestProblem(t *testing.T) {
	b := Start("E:", files, func(disk, file string) error {
		if file == "marks.txt" {
			return errors.New("disk full")
		}
		return nil
	}, has40)

	got := ""
	for start := time.Now(); got == "" && time.Since(start) < 3*time.Second; {
		got = b.Problem() // the screen asks again and again
	}
	if want := "marks.txt: disk full"; got != want {
		t.Errorf("Problem = %q, want %q", got, want)
	}
	if got, want := b.Summary(), "2 files copied, 40 GB free"; got != want {
		t.Errorf("Summary = %q, want %q", got, want)
	}
}
