// Sound: sends each line on its own, so it can say how many bytes of p arrived before an error.

package download

import (
	"bytes"
	"io"
)

type Download struct {
	io.WriteCloser
	Sent int64
}

func (d *Download) Write(p []byte) (int, error) {
	done := 0
	for len(p) > 0 {
		i := bytes.IndexByte(p, '\n')
		part, used := p, len(p)
		if i >= 0 {
			part, used = append(bytes.Clone(p[:i]), "\r\n"...), i+1
		}
		n, err := d.WriteCloser.Write(part)
		d.Sent += int64(n)
		if err != nil {
			if n == len(part) {
				return done + used, err
			}
			return done + min(n, used-1), err
		}
		done += used
		p = p[used:]
	}
	return done, nil
}
