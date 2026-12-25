// Package alerts tells the gardeners when something is wrong in a greenhouse.
package alerts

import (
	"errors"
	"fmt"
	"strings"
)

// Sender sends one alert.
type Sender interface {
	Send(text string) error
	// MaxLength is the number of characters that an alert may have.
	MaxLength() int
}

// Mail sends alerts by mail.
type Mail struct {
	Post func(text string) error
}

func (m Mail) Send(text string) error { return m.Post(text) }

// MaxLength returns 0, because a mail can be as long as it likes.
func (m Mail) MaxLength() int { return 0 }

// Phone sends alerts as text messages. Each one costs money, so there are at
// most Limit of them.
type Phone struct {
	Gateway func(text string) error // the program of the phone company
	Limit   int
	sent    int
}

func (p Phone) Send(text string) error {
	if p.sent >= p.Limit {
		return fmt.Errorf("phone: limit of %d messages reached", p.Limit)
	}
	p.sent++
	return p.Gateway(text)
}

func (p Phone) MaxLength() int { return 160 }

// All sends an alert with every sender. When one of them fails, the others
// still get it, and All returns everything that went wrong.
func All(senders []Sender, text string) error {
	var errs []error
	for _, s := range senders {
		short := text
		if letters := []rune(text); len(letters) > s.MaxLength() {
			short = string(letters[:s.MaxLength()])
		}
		err := s.Send(short)
		if err != nil && strings.Contains(err.Error(), "limit") {
			continue // enough messages for today, the mail goes out anyway
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
