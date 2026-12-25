package c05

import (
	"sync"
	"time"
)

type Map struct {
	mu    sync.Mutex
	bikes map[string]int
}

func (m *Map) KeepFresh(load func() map[string]int) {
	go func() {
		for {
			bikes := load()
			m.mu.Lock()
			m.bikes = bikes
			m.mu.Unlock()
			time.Sleep(time.Minute)
		}
	}()
}
