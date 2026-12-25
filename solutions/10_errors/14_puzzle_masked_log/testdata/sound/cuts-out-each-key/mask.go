// Sound: looks for one key after the other and holds back what could be the beginning of the next.

package maskedlog

import (
	"bytes"
	"io"
)

type Masker struct {
	w    io.Writer
	gap  bool // the last piece was lost
	key  []byte
	held []byte
}

func New(w io.Writer, key string) *Masker { return &Masker{w: w, key: []byte(key)} }

func (m *Masker) Write(p []byte) (int, error) {
	if len(m.key) == 0 {
		return m.w.Write(p)
	}
	m.held = append(m.held, p...)
	var out []byte
	for {
		i := bytes.Index(m.held, m.key)
		if i < 0 {
			break
		}
		out = append(append(out, m.held[:i]...), "***"...)
		m.held = m.held[i+len(m.key):]
	}
	keep := min(len(m.key)-1, len(m.held))
	for !bytes.HasPrefix(m.key, m.held[len(m.held)-keep:]) {
		keep--
	}
	out = append(out, m.held[:len(m.held)-keep]...)
	m.held = bytes.Clone(m.held[len(m.held)-keep:])
	if len(out) == 0 {
		return len(p), nil
	}
	if err := m.send(out); err != nil {
		return 0, err
	}
	return len(p), nil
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

func (m *Masker) Close() error {
	if len(m.held) == 0 {
		return nil
	}
	held := m.held
	m.held = nil
	err := m.send(held)
	return err
}
