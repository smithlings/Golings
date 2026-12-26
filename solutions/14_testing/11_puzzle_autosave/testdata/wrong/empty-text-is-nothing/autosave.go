// Wrong: the author deletes everything, and the next day the old text is there again.

package autosave

import (
	"time"
)

type Editor struct {
	keys chan string
	done chan struct{}
}

func New(save func(text string)) *Editor {
	e := &Editor{keys: make(chan string), done: make(chan struct{})}
	go e.run(save)
	return e
}

func (e *Editor) Type(text string) { e.keys <- text }

func (e *Editor) Close() {
	close(e.keys)
	<-e.done
}

func (e *Editor) run(save func(string)) {
	defer close(e.done)
	var (
		text        string
		dirty, busy bool
		first, last time.Time
		saved       = make(chan struct{}, 1)
		keys        = e.keys
	)
	for {
		var moment <-chan time.Time
		if dirty && text != "" && !busy {
			if keys == nil {
				moment = time.After(0)
			} else {
				at := last.Add(2 * time.Second)
				if limit := first.Add(10 * time.Second); limit.Before(at) {
					at = limit
				}
				moment = time.After(time.Until(at))
			}
		}
		if keys == nil && (!dirty || text == "") && !busy {
			return
		}
		select {
		case t, ok := <-keys:
			if !ok {
				keys = nil
				continue
			}
			text = t
			last = time.Now()
			if !dirty {
				first, dirty = last, true
			}
		case <-moment:
			dirty, busy = false, true
			go func(text string) {
				save(text)
				saved <- struct{}{}
			}(text)
		case <-saved:
			busy = false
		}
	}
}
