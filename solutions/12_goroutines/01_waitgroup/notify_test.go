package waitgroup

import (
	"sync"
	"testing"
	"time"
)

func TestNotifyAllWaits(t *testing.T) {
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
			t.Errorf("no email to %s by the time NotifyAll returned: wait for the goroutines", user)
		}
	}
}

func TestNotifyAllIsConcurrent(t *testing.T) {
	users := make([]string, 20)
	start := time.Now()
	NotifyAll(users, func(string) { time.Sleep(50 * time.Millisecond) })
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Errorf("20 sends of 50ms took %v: they ran one after another, keep them in goroutines", elapsed)
	}
}
