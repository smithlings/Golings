// Sound: one loop with one timer, set to whichever moment comes first.

package autosave

import "time"

// Editor has one loop with one timer. The timer is set to whichever moment comes first.
type Editor struct {
	keys chan string
	end  chan struct{}
}

func New(save func(text string)) *Editor {
	e := &Editor{make(chan string), make(chan struct{})}
	go func() {
		defer close(e.end)
		var text string
		var dirty, closing bool
		var first, last time.Time
		done := make(chan struct{}, 1)
		saving := false
		timer := time.NewTimer(time.Hour)
		defer timer.Stop()
		keys := e.keys
		for !closing || dirty || saving {
			if dirty && !saving {
				at := last.Add(2 * time.Second)
				if limit := first.Add(10 * time.Second); limit.Before(at) {
					at = limit
				}
				if closing || !time.Now().Before(at) {
					dirty, saving = false, true
					go func(text string) { save(text); done <- struct{}{} }(text)
				} else {
					timer.Reset(time.Until(at))
				}
			}
			if closing && !dirty && !saving {
				return
			}
			select {
			case k, ok := <-keys:
				if !ok {
					keys, closing = nil, true
					continue
				}
				last = time.Now()
				if !dirty {
					first = last
				}
				text, dirty = k, true
			case <-timer.C:
			case <-done:
				saving = false
			}
		}
	}()
	return e
}

func (e *Editor) Type(text string) { e.keys <- text }
func (e *Editor) Close()           { close(e.keys); <-e.end }
