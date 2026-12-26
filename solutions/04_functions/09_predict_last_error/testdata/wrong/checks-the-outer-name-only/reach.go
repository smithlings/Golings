// Wrong: the inner err still hides the outer one, so the start value comes back each time.

package lasterror

import "errors"

var ErrNoAddress = errors.New("the printer has no address")

// Reach returns the first address for which ask returns no error.
func Reach(addresses []string, ask func(address string) error) (string, error) {
	err := ErrNoAddress
	for _, address := range addresses {
		if err := ask(address); err != nil {
			continue
		}
		return address, nil
	}
	return "", err
}
