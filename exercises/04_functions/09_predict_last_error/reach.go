// I AM NOT DONE

// The office printer has more than one address: the cable, the wireless network and
// an old name that some computers still use. Reach asks one after the other and
// returns the first address that answers.
//
// Most mornings this works. Today the printer was switched off, and the people in
// the office did not see what they should have seen. This code compiles, and go vet
// finds nothing in it.
//
// Done when:
//
//   - Reach returns the first address that answers, and does not ask the ones
//     after it.
//   - When none answers, Reach returns "" and an error. errors.Is finds the error
//     of the last address in it, and does not find ErrNoAddress.
//   - Without any address, Reach returns "" and ErrNoAddress. That is so for nil and
//     for an empty list.
package lasterror

import "errors"

var ErrNoAddress = errors.New("the printer has no address")

// Reach returns the first address for which ask returns no error.
func Reach(addresses []string, ask func(address string) error) (string, error) {
	var err error
	for _, address := range addresses {
		if err := ask(address); err != nil {
			continue
		}
		return address, nil
	}
	return "", err
}
