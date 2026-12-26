package c03

import "io"

func WriteReport(w io.WriteCloser, report string) error {
	var err error
	defer func() {
		if closeErr := w.Close(); err == nil {
			err = closeErr
		}
	}()
	_, err = io.WriteString(w, report)
	return err
}
