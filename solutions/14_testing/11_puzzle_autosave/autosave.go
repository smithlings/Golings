// An editor saves the text by itself. The first version saved with each key, and the disk was
// busy all day. The second one waited for a pause, and an author who typed for an hour without
// one lost the hour when the power failed.
//
// This is a puzzle. Fill in PREDICT.md first. The first failing test is the next small step.
//
// The tests run in a synctest bubble (14_testing/07), so all times are exact and no test waits.
// The clock of a bubble stands still while a goroutine waits for a mutex. So never hold a mutex
// while save runs, and let whoever has to wait for a save wait on a channel.
//
// Done when: the Editor that New(save) returns saves at the right moments.
//
//   - Type(text) is called after each key that changes the text, with the whole text. It
//     returns at once, also while a save is running. When the author deletes everything, the
//     text is "", and this is saved like any other text. It can be the first text of all, when
//     an old one was opened.
//   - The newest text is saved 2 seconds after the last key, and no later than 10 seconds
//     after the first key that is not saved yet. Text that is saved is not saved again.
//   - A save can take long, and two never run at the same time. A key during a save is not
//     part of it. If its moment comes meanwhile, the next save starts when this one is done, and
//     takes the text that is the newest then. If another key came after that moment, both are
//     right: to save when this one is done, or to wait for the pause after the last key.
//   - Close saves at once what is not saved yet, and returns when all of it is saved. Then
//     nothing is left running, and nothing is saved any more.
//
// save cannot fail, it tries until it has worked. One goroutine calls Type and Close, and it
// calls Close once, at the end.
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
