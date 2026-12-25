// Wrong: one Write becomes several. When one in the middle fails, the key can come together from what is around the gap.

package maskedlog

import (
	"bytes"
	"io"
)

type Masker struct {
	w    io.Writer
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
	for len(out) > 0 {
		n := min(3, len(out))
		if _, err := m.w.Write(out[:n]); err != nil {
			return 0, err
		}
		out = out[n:]
	}
	return len(p), nil
}

func (m *Masker) Close() error {
	if len(m.held) == 0 {
		return nil
	}
	held := m.held
	m.held = nil
	_, err := m.w.Write(held)
	return err
}
