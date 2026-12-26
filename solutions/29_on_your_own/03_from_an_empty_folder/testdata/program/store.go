package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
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
	t, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s holds something that trip did not write: %w", path, err)
	}
	return t, nil
}

// parse adds everything in data to a new list, so the same rules hold as for a command.
func parse(data []byte) (*Trip, error) {
	var saved, t Trip
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&saved); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("there is more after the list")
	}
	// null and {} are JSON too, and trip never saves a list without friends.
	if len(saved.Friends) == 0 {
		return nil, errors.New("there are no friends in it")
	}
	for _, name := range saved.Friends {
		if err := t.AddFriend(name); err != nil {
			return nil, err
		}
	}
	for _, e := range saved.Expenses {
		if err := t.AddExpense(e); err != nil {
			return nil, err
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
