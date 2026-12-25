// Wrong: an empty list that is not nil gives no address and no error.

package lasterror

import "errors"

var ErrNoAddress = errors.New("the printer has no address")

// Reach returns the first address for which ask returns no error.
func Reach(addresses []string, ask func(address string) error) (string, error) {
	if addresses == nil {
		return "", ErrNoAddress
	}
	var err error
	for _, address := range addresses {
		if err = ask(address); err == nil {
			return address, nil
		}
	}
	return "", err
}
