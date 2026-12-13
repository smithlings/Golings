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
// TODO:
//  1. Fall back to "light" only when the error is ErrNoSettings.
//  2. Return any other error, wrapped as "theme for <user>: <cause>".
package theme

import (
	"errors"
	"fmt"
)

var ErrNoSettings = errors.New("no saved settings")

// For looks up the user's theme with load.
func For(load func(user string) (string, error), user string) (string, error) {
	theme, err := load(user)
	if errors.Is(err, ErrNoSettings) {
		return "light", nil
	}
	if err != nil {
		return "", fmt.Errorf("theme for %s: %w", user, err)
	}
	return theme, nil
}
