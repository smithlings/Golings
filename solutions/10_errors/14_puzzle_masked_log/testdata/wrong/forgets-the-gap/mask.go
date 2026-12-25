// Wrong: the text before a lost piece and the text after it come together as the key.

package maskedlog

import (
	"bytes"
	"io"
)

// Masker passes text on to a writer, without the key.
type Masker struct {
	w    io.Writer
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
	if _, err := m.w.Write(text[:cut]); err != nil {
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

// Close sends the held text. No more comes, so it is not the start of a key.
func (m *Masker) Close() error {
	_, err := m.w.Write(m.held)
	m.held = nil
	return err
}
