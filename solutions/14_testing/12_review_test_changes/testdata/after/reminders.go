// Package reminders writes to the members of a library whose books are late.
package reminders

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNoAddress is wrapped by the error from Letter when we do not know where a
// member lives. The program puts those members on the list of people to phone.
var ErrNoAddress = errors.New("no address")

// Member is somebody whose book is late.
type Member struct {
	Name     string
	Address  string // such as "12 Mill Road, Leeds"
	FeeCents int
}

// Letter returns the letter for a member. Street and town have a line each, and
// the fee looks like a price in a shop.
func Letter(m Member) (string, error) {
	street, town, ok := strings.Cut(m.Address, ", ")
	if !ok {
		return "", fmt.Errorf("letter for %s: no town in the address %q", m.Name, m.Address)
	}
	if street == "" {
		return "", fmt.Errorf("letter for %s: %w", m.Name, ErrNoAddress)
	}
	return fmt.Sprintf("%s\n%s\n%s\n\nYour book is late. The fee is %d.%d.\n",
		m.Name, street, town, m.FeeCents/100, m.FeeCents%100), nil
}

// Outbox sends letters in the background, one after the other.
type Outbox struct {
	letters chan string
	done    chan struct{}
}

// Open returns an Outbox that sends each letter with send.
func Open(send func(letter string)) *Outbox {
	o := &Outbox{letters: make(chan string, 100), done: make(chan struct{})}
	go func() {
		defer close(o.done)
		for letter := range o.letters {
			send(letter)
		}
	}()
	return o
}

// Add puts a letter into the outbox.
func (o *Outbox) Add(letter string) { o.letters <- letter }

// Close returns when every letter has been sent.
func (o *Outbox) Close() {
	close(o.letters)
	<-o.done
}
