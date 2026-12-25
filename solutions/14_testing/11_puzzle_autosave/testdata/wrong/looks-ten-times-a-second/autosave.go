// Wrong: it is late by up to 100 ms, and it works all day for an author who is at lunch.

package autosave

import (
	"sync"
	"time"
)

type Editor struct {
	mu          sync.Mutex
	text        string
	dirty       bool
	first, last time.Time
	stop, done  chan struct{}
}

func New(save func(text string)) *Editor {
	e := &Editor{stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(e.done)
		look := func(all bool) {
			e.mu.Lock()
			due := e.dirty && (all || time.Since(e.last) >= 2*time.Second || time.Since(e.first) >= 10*time.Second)
			text := e.text
			if due {
				e.dirty = false
			}
			e.mu.Unlock()
			if due {
				save(text)
			}
		}
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				look(false)
			case <-e.stop:
				look(true)
				return
			}
		}
	}()
	return e
}

func (e *Editor) Type(text string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.text, e.last = text, time.Now()
	if !e.dirty {
		e.dirty, e.first = true, e.last
	}
}

func (e *Editor) Close() {
	close(e.stop)
	<-e.done
}
