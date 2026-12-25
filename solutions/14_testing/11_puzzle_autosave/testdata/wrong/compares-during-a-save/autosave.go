// Wrong: a key during a save is compared with the text from the save before, which is not on the disk for long.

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
		onDisk      string
		known       bool
		dirty, busy bool
		first, last time.Time
		saved       = make(chan string, 1)
		keys        = e.keys
	)
	for {
		var moment <-chan time.Time
		if dirty && !busy {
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
		if keys == nil && !dirty && !busy {
			return
		}
		select {
		case t, ok := <-keys:
			if !ok {
				keys = nil
				continue
			}
			text = t
			if known && text == onDisk {
				dirty = false
				continue
			}
			last = time.Now()
			if !dirty {
				first, dirty = last, true
			}
		case <-moment:
			dirty, busy = false, true
			go func(text string) {
				save(text)
				saved <- text
			}(text)
		case onDisk = <-saved:
			busy, known = false, true
		}
	}
}
