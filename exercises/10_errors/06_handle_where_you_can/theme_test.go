package theme

import (
	"errors"
	"fmt"
	"testing"
)

var errDBDown = errors.New("connection refused")

func load(user string) (string, error) {
	switch user {
	case "ada":
		return "dark", nil
	case "new":
		return "", fmt.Errorf("settings for %s: %w", user, ErrNoSettings)
	default:
		return "", errDBDown
	}
}

func TestFor(t *testing.T) {
	if got, err := For(load, "ada"); err != nil || got != "dark" {
		t.Errorf(`For("ada") = %q, %v; want "dark", nil`, got, err)
	}
	if got, err := For(load, "new"); err != nil || got != "light" {
		t.Errorf(`For("new") = %q, %v; want the default "light", nil`, got, err)
	}
	_, err := For(load, "grace")
	if !errors.Is(err, errDBDown) {
		t.Fatalf(`For("grace") error = %v; a database failure must reach the caller`, err)
	}
	if err.Error() != "theme for grace: connection refused" {
		t.Errorf("error = %q, want %q", err, "theme for grace: connection refused")
	}
}
