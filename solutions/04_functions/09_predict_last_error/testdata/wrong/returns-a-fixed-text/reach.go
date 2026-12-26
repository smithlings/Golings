// Wrong: nobody learns why the printer did not answer.

package lasterror

import "errors"

var ErrNoAddress = errors.New("the printer has no address")

// Reach returns the first address for which ask returns no error.
func Reach(addresses []string, ask func(address string) error) (string, error) {
	if len(addresses) == 0 {
		return "", ErrNoAddress
	}
	for _, address := range addresses {
		if err := ask(address); err != nil {
			continue
		}
		return address, nil
	}
	return "", errors.New("the printer does not answer")
}
