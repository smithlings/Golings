// A key must never appear in the log, however the text is cut into pieces on its way.
//
// A shop sends its log to a company that searches it for problems. Now and then a
// library writes the secret key of the payment service into it. Everything goes
// through a Masker, which writes "***" in place of the key.
//
// Nobody knows how the log arrives. A library may write a whole page at once, or
// half a word. The log never ends while the shop is open, and people watch it live.
//
// Several solutions are good. Fill in PREDICT.md first. The tests come in the order
// in which the parts are usually solved, so look at the first one that fails.
// After a panic, the tests below it have not run.
//
// Done when: New(w, key) returns a Masker for w, and
//
//   - what arrives at w is the text with "***" for each key. That is what
//     strings.ReplaceAll would make of the whole text, for every way to cut it. A key
//     never contains a star.
//   - text does not stay behind. Between two calls of Write, the Masker keeps back
//     fewer bytes than the key has.
//   - Close sends what is left. It does not close w. Nobody writes after it, but
//     somebody may call Close again, and that sends nothing more.
//   - Write keeps the promises in the documentation of io.Writer, which include what
//     it may do with p.
//   - when w returns an error, the call of Write or Close in which that happened
//     returns it. Some of the text may be lost then, and what is around the gap must not
//     become the key; the Masker may write a mark there. w may work again later, and what is
//     written after that arrives, without the key. When w returns an error, nothing of that
//     piece has arrived.
//   - with an empty key, nothing is masked and none of the text is kept back.
package maskedlog

import (
	"bytes"
	"io"
)

// Masker passes text on to a writer, without the key.
type Masker struct {
	w    io.Writer
	gap  bool // the last piece was lost
	key  []byte
	held []byte // the end of the text so far, when a key may start there
}

func New(w io.Writer, key string) *Masker {
	return &Masker{w: w, key: []byte(key)}
}

func (m *Masker) Write(p []byte) (int, error) {
	if len(m.key) == 0 {
		return m.w.Write(p)
	}
	// append copies p, which belongs to the caller again after this call.
	text := bytes.ReplaceAll(append(m.held, p...), m.key, []byte("***"))
	cut := len(text) - m.unfinished(text)
	m.held = text[cut:]
	if err := m.send(text[:cut]); err != nil {
		return 0, err
	}
	return len(p), nil
}

// unfinished returns the length of the longest end of text that a key starts with.
func (m *Masker) unfinished(text []byte) int {
	for n := min(len(m.key)-1, len(text)); n > 0; n-- {
		if bytes.HasSuffix(text, m.key[:n]) {
			return n
		}
	}
	return 0
}

// send passes text on. After a gap it writes a mark first, so that the text on both
// sides of the gap cannot come together as the key.
func (m *Masker) send(text []byte) error {
	if len(text) == 0 {
		return nil
	}
	if m.gap {
		text = append([]byte("***"), text...)
	}
	_, err := m.w.Write(text)
	m.gap = err != nil
	return err
}

// Close sends the held text. No more comes, so it is not the start of a key.
func (m *Masker) Close() error {
	err := m.send(m.held)
	m.held = nil
	return err
}
