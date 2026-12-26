// Sound: io.WriteString sends the line ends. It uses a WriteString method when the writer has one.

package download

import (
	"io"
	"strings"
)

type Download struct {
	io.WriteCloser
	Sent int64
}

func (d *Download) Write(p []byte) (int, error) {
	done := 0
	for line := range strings.Lines(string(p)) {
		text, ends := strings.CutSuffix(line, "\n")
		if err := d.send(text); err != nil {
			return done, err
		}
		if ends {
			if err := d.send("\r\n"); err != nil {
				return done, err
			}
		}
		done += len(line)
	}
	return done, nil
}

func (d *Download) send(text string) error {
	if text == "" {
		return nil
	}
	n, err := io.WriteString(d.WriteCloser, text)
	d.Sent += int64(n)
	return err
}
