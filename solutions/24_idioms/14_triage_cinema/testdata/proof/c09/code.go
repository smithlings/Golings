package c09

import (
	"fmt"
	"io"
)

func WriteBookings(w io.WriteCloser, bookings []string) (err error) {
	defer func() {
		if closeErr := w.Close(); err == nil {
			err = closeErr
		}
	}()
	for _, booking := range bookings {
		if _, err = fmt.Fprintln(w, booking); err != nil {
			return
		}
	}
	return
}
