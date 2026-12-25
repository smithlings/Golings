// Wrong: when the shorter start does not fit either, it forgets to look for a still shorter one.

package maskedlog

import (
	"bytes"
	"io"
)

type Masker struct {
	w     io.Writer
	gap   bool // the last piece was lost
	key   []byte
	match int // how many bytes of the key have arrived
}

func New(w io.Writer, key string) *Masker {
	return &Masker{w: w, key: []byte(key)}
}

func (m *Masker) Write(p []byte) (int, error) {
	if len(m.key) == 0 {
		return m.w.Write(p)
	}
	var out bytes.Buffer
	for _, b := range p {
		if b != m.key[m.match] {
			shorter := m.border()
			out.Write(m.key[:m.match-shorter])
			m.match = shorter
		}
		if b != m.key[m.match] {
			out.Write(m.key[:m.match])
			out.WriteByte(b)
			m.match = 0
			continue
		}
		m.match++
		if m.match == len(m.key) {
			out.WriteString("***")
			m.match = 0
		}
	}
	if err := m.send(out.Bytes()); err != nil {
		return 0, err
	}
	return len(p), nil
}

// border returns the longest shorter start of the key that the matched bytes end with.
func (m *Masker) border() int {
	for n := m.match - 1; n > 0; n-- {
		if bytes.HasSuffix(m.key[:m.match], m.key[:n]) {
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

func (m *Masker) Close() error {
	err := m.send(m.key[:m.match])
	m.match = 0
	return err
}
