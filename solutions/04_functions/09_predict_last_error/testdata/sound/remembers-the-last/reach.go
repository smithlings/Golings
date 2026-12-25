// Sound: err belongs to one round of the loop, and a variable outside keeps the last one.

package lasterror

import "errors"

var ErrNoAddress = errors.New("the printer has no address")

// Reach returns the first address for which ask returns no error.
func Reach(addresses []string, ask func(address string) error) (string, error) {
	last := ErrNoAddress
	for _, address := range addresses {
		err := ask(address)
		if err == nil {
			return address, nil
		}
		last = err
	}
	return "", last
}
