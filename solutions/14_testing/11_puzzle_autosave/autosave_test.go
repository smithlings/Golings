package autosave

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// disk notes when each save starts, and what it saves.
type disk struct {
	mu      sync.Mutex
	start   time.Time
	takes   time.Duration
	running int
	saves   []string // "2s a" is a save of "a" that started after 2 seconds
	twoAt   []string // the saves that started while another one was running
}

func (d *disk) save(text string) {
	entry := fmt.Sprintf("%v %s", time.Since(d.start), text)
	d.mu.Lock()
	d.saves = append(d.saves, entry)
	if d.running++; d.running > 1 {
		d.twoAt = append(d.twoAt, entry)
	}
	d.mu.Unlock()
	time.Sleep(d.takes)
	d.mu.Lock()
	d.running--
	d.mu.Unlock()
}

// bubble runs f in a synctest bubble and says whether a goroutine was left behind. A clock
// outside the bubble goes on when the one inside stands still, and then stops the tests.
func bubble(t *testing.T, f func(t *testing.T)) (left bool) {
	t.Helper()
	watch := time.AfterFunc(5*time.Second, func() {
		all := make([]byte, 1<<20)
		all = all[:runtime.Stack(all, true)]
		why := "A goroutine never stops to wait. Look for a loop that goes round and round without\ndoing anything. Which case of its select is ready each time?"
		if bytes.Contains(all, []byte("Mutex.Lock")) || bytes.Contains(all, []byte("Mutex.RLock")) {
			why = "A goroutine waits for a mutex, and whoever has locked it does not give it back.\nIs it held while save runs, or while Close waits for a save? Or does a return skip the Unlock?"
		}
		fmt.Printf("--- FAIL: %s\nThe clock of the bubble stands still.\n%s\n", t.Name(), why)
		os.Exit(1)
	})
	defer watch.Stop()
	defer func() {
		if r := recover(); r != nil {
			if left = strings.Contains(fmt.Sprint(r), "main bubble goroutine has exited"); !left {
				t.Fatalf("Type or Close waits for something that never happens: %v", r)
			}
		}
	}()
	synctest.Test(t, f)
	return false
}

// author types one letter at each of these times, closes the window at the last one, and
// gets the times and texts of all saves. A save takes as long as takes says.
func author(t *testing.T, takes time.Duration, keys []time.Duration, end time.Duration, closed time.Duration, want ...string) {
	t.Helper()
	bubble(t, func(t *testing.T) {
		t.Helper()
		d := &disk{start: time.Now(), takes: takes}
		e := New(d.save)
		text := ""
		for i, at := range keys {
			time.Sleep(at - time.Since(d.start))
			text += string(rune('a' + i%26))
			e.Type(text)
			if now := time.Since(d.start); now != at {
				t.Errorf("Type was called at %v and returned at %v, want it to return at once", at, now)
			}
		}
		time.Sleep(end - time.Since(d.start))
		e.Close()
		if now := time.Since(d.start); now != closed {
			t.Errorf("Close was called at %v and returned at %v, want %v", end, now, closed)
		}
		time.Sleep(time.Minute)
		d.mu.Lock()
		defer d.mu.Unlock()
		if !slices.Equal(d.saves, want) {
			t.Errorf("keys at %v, Close at %v, and a save takes %v:\n got the saves %s\nwant the saves %s",
				keys, end, takes, strings.Join(d.saves, ", "), strings.Join(want, ", "))
		}
		if len(d.twoAt) > 0 {
			t.Errorf("these saves started while another one was running: %q", d.twoAt)
		}
	})
}

const (
	ms  = time.Millisecond
	sec = time.Second
)

func TestPause(t *testing.T) {
	author(t, 0, []time.Duration{0}, 30*sec, 30*sec, "2s a")
	author(t, 0, []time.Duration{0, 1 * sec, 2500 * ms, 7 * sec}, 30*sec, 30*sec, "4.5s abc", "9s abcd")
	author(t, 0, []time.Duration{33*ms + 1}, 30*sec, 30*sec, "2.033000001s a")
}

func TestNoPause(t *testing.T) {
	var keys []time.Duration
	for i := range 26 {
		keys = append(keys, time.Duration(i)*900*ms) // the last one at 22.5s
	}
	all := "abcdefghijklmnopqrstuvwxyz"
	author(t, 0, keys, 60*sec, 60*sec, "10s "+all[:12], "20.8s "+all[:24], "24.5s "+all)
}

func TestClose(t *testing.T) {
	author(t, 0, nil, 5*sec, 5*sec)
	author(t, 0, []time.Duration{0}, 500*ms, 500*ms, "500ms a")
	author(t, 0, []time.Duration{0}, 3*sec, 3*sec, "2s a")
}

func TestSlowSave(t *testing.T) {
	// The key at 3s is not part of the save that starts at 2s.
	author(t, 5*sec, []time.Duration{0, 3 * sec}, 60*sec, 60*sec, "2s a", "7s ab")
	author(t, 5*sec, []time.Duration{0, 6 * sec}, 60*sec, 60*sec, "2s a", "8s ab")
	// Never a pause, and the 10 seconds count from the first key after a save has started.
	var keys []time.Duration
	for i := range 14 {
		keys = append(keys, time.Duration(i)*1700*ms) // the last one at 22.1s
	}
	author(t, 3*sec, keys, 60*sec, 60*sec, "10s abcdef", "20.2s abcdefghijkl", "24.1s abcdefghijklmn")
}

func TestCloseDuringSave(t *testing.T) {
	author(t, 5*sec, []time.Duration{0}, 4*sec, 7*sec, "2s a")
	author(t, 5*sec, []time.Duration{0, 3 * sec}, 4*sec, 12*sec, "2s a", "7s ab")
}

// The save of "ab" is due at 5s and waits until 7s. Meanwhile the author closes the window or
// types another key.
func TestSaveWaits(t *testing.T) {
	author(t, 5*sec, []time.Duration{0, 3 * sec}, 6*sec, 12*sec, "2s a", "7s ab")
	bubble(t, func(t *testing.T) {
		d := &disk{start: time.Now(), takes: 5 * sec}
		e := New(d.save)
		for _, text := range []string{"a", "ab", "abc"} {
			e.Type(text)
			time.Sleep(3 * sec)
		}
		time.Sleep(time.Minute)
		e.Close()
		// 2 seconds after the last key is 8s, and a save was due already.
		if early, late := []string{"2s a", "7s abc"}, []string{"2s a", "8s abc"}; !slices.Equal(d.saves, early) && !slices.Equal(d.saves, late) {
			t.Errorf("keys at 0s, 3s and 6s, and a save takes 5s: got the saves %q, want %q or %q", d.saves, early, late)
		}
	})
}

func TestEverythingDeleted(t *testing.T) {
	bubble(t, func(t *testing.T) {
		d := &disk{start: time.Now()}
		e := New(d.save)
		e.Type("a")
		time.Sleep(3 * sec)
		e.Type("")
		time.Sleep(3 * sec)
		e.Type("b")
		e.Type("")
		e.Close()
		if want := []string{"2s a", "5s ", "6s "}; !slices.Equal(d.saves, want) && !slices.Equal(d.saves, want[:2]) {
			t.Errorf("the author types a, deletes it at 3s, and closes at 6s: got the saves %q, want %q", d.saves, want[:2])
		}
	})
}

// Each author ends with a text that the disk does not have.
func TestLastTextIsSaved(t *testing.T) {
	type key struct {
		at   time.Duration
		text string
	}
	for _, tt := range []struct {
		name  string
		takes time.Duration
		keys  []key
		end   time.Duration
		want  []string
	}{
		{"deletes an old text and waits", 0, []key{{0, ""}}, 3 * sec, []string{"2s "}},
		{"deletes an old text and closes", 0, []key{{0, ""}}, 1 * sec, []string{"1s "}},
		{"deletes a saved text and closes", 0, []key{{0, "a"}, {3 * sec, ""}}, 3 * sec, []string{"2s a", "3s "}},
		{"takes the b back while ab is being saved", 5 * sec, []key{{0, "a"}, {10 * sec, "ab"}, {13 * sec, "a"}}, 60 * sec, []string{"2s a", "12s ab", "17s a"}},
		{"deletes everything while a is being saved", 5 * sec, []key{{0, "a"}, {3 * sec, ""}}, 4 * sec, []string{"2s a", "7s "}},
	} {
		bubble(t, func(t *testing.T) {
			d := &disk{start: time.Now(), takes: tt.takes}
			e := New(d.save)
			for _, k := range tt.keys {
				time.Sleep(k.at - time.Since(d.start))
				e.Type(k.text)
			}
			time.Sleep(tt.end - time.Since(d.start))
			e.Close()
			if !slices.Equal(d.saves, tt.want) {
				t.Errorf("an author who %s: got the saves %q, want %q", tt.name, d.saves, tt.want)
			}
		})
	}
}

func TestNothingLeftRunning(t *testing.T) {
	if bubble(t, func(t *testing.T) {
		e := New(func(string) {})
		e.Type("a")
		time.Sleep(3 * sec)
		e.Close()
	}) {
		t.Error("Close has returned, and a goroutine of the Editor is still waiting")
	}
}
