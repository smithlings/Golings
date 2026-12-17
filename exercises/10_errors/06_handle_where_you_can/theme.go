// I AM NOT DONE

// Handle an error where you know what to do about it, and only there.
// "No saved settings" is an expected condition with an obvious answer: use
// the default. "The database is down" is not something a theme lookup can
// fix, so it goes back up to a caller that can (show an error page, retry).
//
// Swallowing every error turns an outage into wrong behaviour that nobody
// notices:
//
//	if err != nil {
//		return defaultValue, nil // hides real failures
//	}
//
// Branch on the specific condition with errors.Is, and return the rest.
//
// Done when: For returns the saved theme, "light" when the lookup fails with
// ErrNoSettings (even wrapped), and any other error wrapped as
// "theme for <user>: <cause>".
package theme

import "errors"

var ErrNoSettings = errors.New("no saved settings")

// For looks up the user's theme with load.
func For(load func(user string) (string, error), user string) (string, error) {
	theme, err := load(user)
	if err != nil {
		return "light", nil
	}
	return theme, nil
}
