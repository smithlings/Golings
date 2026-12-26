package semaphore

import (
	"fmt"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestResizeAllLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		images := make([]string, 20)
		for i := range images {
			images[i] = fmt.Sprintf("photo-%02d.jpg", i)
		}
		var running, peak, done atomic.Int32
		ResizeAll(images, 3, func(string) {
			now := running.Add(1)
			for {
				old := peak.Load()
				if now <= old || peak.CompareAndSwap(old, now) {
					break
				}
			}
			time.Sleep(time.Second) // fake clock: instant
			running.Add(-1)
			done.Add(1)
		})
		if got := done.Load(); got != 20 {
			t.Errorf("%d images resized, want 20", got)
		}
		if got := peak.Load(); got > 3 {
			t.Errorf("%d resizes ran at once, want at most 3", got)
		}
		if got := peak.Load(); got < 3 {
			t.Errorf("only %d resizes ran at once, want 3 at a time", got)
		}
	})
}
