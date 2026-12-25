// Package settings reads and writes the shop's settings file.
package settings

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

// ErrMissing is wrapped by the error from Load when there is no file.
// The setup page checks for it with errors.Is.
var ErrMissing = errors.New("no settings file")

// Settings are the values the shop owner can change.
type Settings struct {
	Currency         string
	FreeShippingFrom int // in cents; 0 means shipping is always free
}

// Load reads the settings at path. A key that is not in the file keeps its
// default: EUR, and free shipping from 50.00.
func Load(path string) (Settings, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, ErrMissing
	}
	if err != nil {
		return Settings{}, err
	}
	defer f.Close()
	return parse(f)
}

func parse(r io.Reader) (Settings, error) {
	s := Settings{Currency: "EUR", FreeShippingFrom: 5000}
	lines := bufio.NewScanner(r)
	for lines.Scan() {
		key, value, _ := strings.Cut(lines.Text(), "=")
		switch key {
		case "currency":
			s.Currency = value
		case "free_shipping_from":
			n, err := strconv.Atoi(value)
			if err != nil {
				return Settings{}, fmt.Errorf("free_shipping_from: %w", err)
			}
			s.FreeShippingFrom = n
		}
	}
	return s, lines.Err()
}
