// I AM NOT DONE

// A sentinel error is a package-level value that names a condition callers
// are expected to branch on, like io.EOF or sql.ErrNoRows:
//
//	var ErrExpired = errors.New("session expired")
//
// Return it wrapped with context, and test for it with errors.Is, which
// looks through every layer of %w wrapping. Comparing with == only matches
// the bare value and breaks the moment anyone adds context.
//
// Done when: for a Directory without user 7, Name(7) returns an error that
// errors.Is finds ErrNotFound in, with the message "user 7: not found",
// and Greeting greets a known user by name and an unknown one as "guest".
package users

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

type Directory struct {
	names map[int]string
}

func (d *Directory) Name(id int) (string, error) {
	name, ok := d.names[id]
	if !ok {
		return "", fmt.Errorf("user %d: not found", id)
	}
	return name, nil
}

// Greeting greets a known user by name and anyone else as a guest.
func Greeting(d *Directory, id int) (string, error) {
	name, err := d.Name(id)
	if err == ErrNotFound {
		return "Hello, guest", nil
	}
	if err != nil {
		return "", err
	}
	return "Hello, " + name, nil
}
