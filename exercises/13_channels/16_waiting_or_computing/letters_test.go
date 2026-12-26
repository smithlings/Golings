package waitingorcomputing

import (
	"fmt"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// counter knows how many calls are going on, and how many there were at most.
type counter struct{ now, most atomic.Int64 }

func (c *counter) begin() {
	n := c.now.Add(1)
	for old := c.most.Load(); n > old && !c.most.CompareAndSwap(old, n); {
		old = c.most.Load()
	}
}

func (c *counter) end() { c.now.Add(-1) }

// visit is what one call of ReadAll looked like from outside.
type visit struct {
	texts    []string
	took     time.Duration
	requests int64 // at the same time, at most
	readings int64
}

// readAll calls ReadAll in a synctest bubble, where the clock jumps to the next moment at which
// something happens. A sleep stands for the second at the archive, and another one for the
// tenth of a second that a processor computes. The clock stands still while a goroutine waits for
// a sync.Mutex, so nobody may hold one during a sleep if another goroutine needs it.
func readAll(t *testing.T, photos []string, allowed, processors int) (v visit) {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(processors))
	synctest.Test(t, func(t *testing.T) {
		defer time.Sleep(time.Hour) // what still runs when ReadAll returns can end
		var requests, readings counter
		start := time.Now()
		texts := ReadAll(photos, allowed, func(photo string) []byte {
			requests.begin()
			defer requests.end()
			time.Sleep(time.Second)
			return []byte(photo)
		}, func(scan []byte) string {
			readings.begin()
			defer readings.end()
			time.Sleep(time.Second / 10)
			return "Dear " + string(scan)
		})
		v.texts = slices.Clone(texts) // as they are now, and not after the sleep
		v.took, v.requests, v.readings = time.Since(start), requests.most.Load(), readings.most.Load()
	})
	return v
}

func letters(n int) (photos, texts []string) {
	for i := range n {
		photos = append(photos, fmt.Sprint("photo ", i))
		texts = append(texts, fmt.Sprint("Dear photo ", i))
	}
	return photos, texts
}

func TestTexts(t *testing.T) {
	for _, n := range []int{0, 1, 3, 30} {
		photos, want := letters(n)
		if got := readAll(t, photos, 5, 4).texts; !slices.Equal(got, want) {
			t.Errorf("%d photos: ReadAll = %q, want %q", n, got, want)
		}
	}
}

func TestTwoHundredLetters(t *testing.T) {
	photos, want := letters(200)
	for _, tt := range []struct {
		allowed, processors int
		limit               time.Duration
	}{
		{50, 4, 10 * time.Second},
		{50, 2, 15 * time.Second},
		{8, 4, time.Minute},
	} {
		where := fmt.Sprintf("200 letters, %d requests allowed, %d processors", tt.allowed, tt.processors)
		v := readAll(t, photos, tt.allowed, tt.processors)
		if !slices.Equal(v.texts, want) {
			t.Errorf("%s: the texts are not those of the photos, in their order", where)
		}
		if v.requests > int64(tt.allowed) {
			t.Errorf("%s: the archive got %d requests at the same time", where, v.requests)
		}
		if v.readings > int64(tt.processors) {
			t.Errorf("%s: %d letters were being read at the same time, which needs %d MB of memory", where, v.readings, v.readings*200)
		}
		if v.took > tt.limit {
			t.Errorf("%s: it took %v, want at most %v. At the same time went on: requests %d, readings %d", where, v.took, tt.limit, v.requests, v.readings)
		}
	}
}
