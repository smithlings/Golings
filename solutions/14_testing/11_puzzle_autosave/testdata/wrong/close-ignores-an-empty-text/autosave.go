// Wrong: the author deletes everything and closes the window, and the old text is back.

package autosave

import "time"

const (
	pause = 2 * time.Second
	limit = 10 * time.Second
)

// Editor saves the text of one author.
type Editor struct {
	texts  chan string
	closed chan struct{} // closed when everything is saved
}

func New(save func(text string)) *Editor {
	e := &Editor{texts: make(chan string), closed: make(chan struct{})}
	go e.run(save)
	return e
}

// Type says what the text is now.
func (e *Editor) Type(text string) { e.texts <- text }

// Close is called when the author closes the window.
func (e *Editor) Close() {
	close(e.texts)
	<-e.closed
}

// run is the only one who knows the text and the times, so it needs no lock.
func (e *Editor) run(save func(text string)) {
	defer close(e.closed)
	var (
		texts   = e.texts
		text    string
		unsaved bool
		due     bool             // it is time to save
		paused  <-chan time.Time // starts again with each key
		late    <-chan time.Time // starts with the first key that is not saved
		saving  chan struct{}    // nil while no save is running
	)
	for {
		if unsaved && due && saving == nil {
			unsaved, due, paused, late = false, false, nil, nil
			saving = make(chan struct{})
			go func(text string, done chan struct{}) {
				save(text)
				close(done)
			}(text, saving)
		}
		if texts == nil && !unsaved && saving == nil {
			return
		}
		select {
		case newer, ok := <-texts:
			if !ok {
				texts, due = nil, true
				if text == "" {
					unsaved = false
				}
				continue
			}
			if !unsaved {
				late = time.After(limit)
			}
			text, unsaved = newer, true
			paused = time.After(pause)
		case <-paused:
			due = true
		case <-late:
			due = true
		case <-saving:
			saving = nil
		}
	}
}
