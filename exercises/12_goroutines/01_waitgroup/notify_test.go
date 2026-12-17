package waitgroup

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Both tests run in a synctest bubble, where time.Sleep advances a fake
// clock: the 20ms and 50ms "sends" cost no real time and never flake.
func TestNotifyAllWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { notifyAllWaits(t) })
}

func notifyAllWaits(t *testing.T) {
	users := []string{"ada@example.com", "linus@example.com", "grace@example.com"}
	var mu sync.Mutex
	sent := map[string]bool{}
	NotifyAll(users, func(user string) {
		time.Sleep(20 * time.Millisecond) // an SMTP round trip
		mu.Lock()
		sent[user] = true
		mu.Unlock()
	})
	mu.Lock()
	defer mu.Unlock()
	for _, user := range users {
		if !sent[user] {
			t.Errorf("no email to %s by the time NotifyAll returned: nothing waits for a goroutine started with go, so NotifyAll returned before any send finished. A run that happens to see them all sent is still wrong", user)
		}
	}
}

func TestNotifyAllIsConcurrent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { notifyAllIsConcurrent(t) })
}

func notifyAllIsConcurrent(t *testing.T) {
	users := make([]string, 20)
	start := time.Now()
	NotifyAll(users, func(string) { time.Sleep(50 * time.Millisecond) })
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Errorf("20 sends of 50ms took %v: they ran one after another, keep them in goroutines", elapsed)
	}
}
