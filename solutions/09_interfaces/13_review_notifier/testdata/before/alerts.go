// Package alerts tells the gardeners when something is wrong in a greenhouse.
package alerts

import "errors"

// Sender sends one alert.
type Sender interface {
	Send(text string) error
}

// Mail sends alerts by mail.
type Mail struct {
	Post func(text string) error
}

func (m Mail) Send(text string) error { return m.Post(text) }

// All sends an alert with every sender. When one of them fails, the others
// still get it, and All returns everything that went wrong.
func All(senders []Sender, text string) error {
	var errs []error
	for _, s := range senders {
		if err := s.Send(text); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
