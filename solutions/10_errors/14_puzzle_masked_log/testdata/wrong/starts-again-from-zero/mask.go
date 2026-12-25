// Wrong: after a wrong byte it forgets that the key may have started one byte later.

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
			out.Write(m.key[:m.match])
			m.match = 0
		}
		if b != m.key[m.match] {
			out.WriteByte(b)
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
	return err
}
