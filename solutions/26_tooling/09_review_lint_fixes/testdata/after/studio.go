// Package studio looks after the pots of a pottery class, from the kiln to the customer.
package studio

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // what phones send
	"io"
	"strings"
)

// PhotoSize returns the width and height of a photo of a pot. image.DecodeConfig knows
// the formats whose packages are part of the program.
func PhotoSize(photo io.Reader) (width, height int, err error) {
	cfg, _, err := image.DecodeConfig(photo)
	if err != nil {
		return 0, 0, fmt.Errorf("read photo: %w", err)
	}
	return cfg.Width, cfg.Height, nil
}

// Pot has been in the kiln. It comes out at 200 degrees and cools for a day.
type Pot struct {
	Name       string
	Paid, Cool bool
}

var ErrNotReady = errors.New("this pot cannot go yet")

// HandOut returns an error if the customer cannot take the pot home.
func HandOut(p Pot) error {
	if !p.Paid && !p.Cool {
		return fmt.Errorf("%s: %w", p.Name, ErrNotReady)
	}
	return nil
}

var ErrNoFile = errors.New("no such file")

// Store keeps files on a computer in another town. What is written goes there in
// pieces. Close sends the last piece, and says whether the file has arrived.
type Store interface {
	Create(name string) (io.WriteCloser, error)
	Open(name string) (io.ReadCloser, error) // ErrNoFile if there is none
}

// SaveNames writes the names of the pots that are still in the studio.
func SaveNames(store Store, names []string) error {
	w, err := store.Create("pots.txt")
	if err != nil {
		return fmt.Errorf("save names: %w", err)
	}
	defer func() { _ = w.Close() }()
	for _, name := range names {
		if _, err := fmt.Fprintln(w, name); err != nil {
			return fmt.Errorf("save names: %w", err)
		}
	}
	return nil
}

// LoadNames returns the names that SaveNames wrote, and none if it never ran.
func LoadNames(store Store) ([]string, error) {
	r, err := store.Open("pots.txt")
	if errors.Is(err, ErrNoFile) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load names: %w", err)
	}
	defer func() { _ = r.Close() }()
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("load names: %w", err)
	}
	return strings.FieldsFunc(string(data), func(r rune) bool { return r == '\n' }), nil
}
