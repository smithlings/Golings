// Wrong: treats a damaged file like a missing one, and the next save writes over it.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
)

// load reads the list. Without a file the journey is new. Any other problem is an
// error, because the next save would write over what is there.
func load(path string) (*Trip, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Trip{}, nil
	}
	if err != nil {
		return nil, err
	}
	var t Trip
	if err := json.Unmarshal(data, &t); err != nil {
		return &Trip{}, nil
	}
	for _, e := range t.Expenses {
		if !slices.Contains(t.Friends, e.Who) {
			return nil, fmt.Errorf("%s is damaged: %s has paid and is not a friend", path, e.Who)
		}
	}
	return &t, nil
}

// save writes a second file and renames it, so that an interrupted run leaves the
// old list and not half of the new one.
func save(path string, t *Trip) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
