// Wrong: without an address there is no error either.

package lasterror

import "errors"

var ErrNoAddress = errors.New("the printer has no address")

// Reach returns the first address for which ask returns no error.
func Reach(addresses []string, ask func(address string) error) (string, error) {
	var err error
	for _, address := range addresses {
		if err = ask(address); err == nil {
			return address, nil
		}
	}
	return "", err
}
