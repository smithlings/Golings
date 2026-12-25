// Wrong: after the wait it does not look again whether something is left to save.

package autosave

import (
	"sync"
	"time"
)

type Editor struct {
	save    func(string)
	mu      sync.Mutex
	saving  chan struct{} // full while a save runs
	text    string
	dirty   bool
	first   time.Time
	timer   *time.Timer
	running sync.WaitGroup
}

func New(save func(text string)) *Editor { return &Editor{save: save, saving: make(chan struct{}, 1)} }

func (e *Editor) Type(text string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	e.text = text
	if !e.dirty {
		e.dirty, e.first = true, now
	}
	if e.timer != nil && e.timer.Stop() {
		e.running.Done()
	}
	e.running.Add(1)
	e.timer = time.AfterFunc(min(2*time.Second, e.first.Add(10*time.Second).Sub(now)), func() {
		defer e.running.Done()
		e.flush()
	})
}

func (e *Editor) flush() {
	e.mu.Lock()
	dirty := e.dirty
	e.mu.Unlock()
	if !dirty {
		return
	}
	e.saving <- struct{}{}
	defer func() { <-e.saving }()
	e.mu.Lock()
	text := e.text
	e.dirty = false
	e.mu.Unlock()
	e.save(text)
}

func (e *Editor) Close() {
	e.mu.Lock()
	if e.timer != nil && e.timer.Stop() {
		e.running.Done()
	}
	e.mu.Unlock()
	e.flush()
	e.running.Wait()
}
