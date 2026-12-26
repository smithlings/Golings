// Wrong: a key that arrives in two pieces goes through.

package maskedlog

import (
	"bytes"
	"io"
)

// Masker passes text on to a writer, without the key.
type Masker struct {
	w   io.Writer
	key []byte
}

func New(w io.Writer, key string) *Masker {
	return &Masker{w: w, key: []byte(key)}
}

func (m *Masker) Write(p []byte) (int, error) {
	if len(m.key) == 0 {
		return m.w.Write(p)
	}
	_, err := m.w.Write(bytes.ReplaceAll(p, m.key, []byte("***")))
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func (m *Masker) Close() error {
	return nil
}
