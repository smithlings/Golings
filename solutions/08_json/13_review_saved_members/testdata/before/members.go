// Package members keeps the people of a climbing hall in a file.
package members

import (
	"encoding/json"
	"fmt"
	"os"
)

// Level says what somebody is in the hall.
type Level int

const (
	Guest Level = iota
	Member
	Trainer
)

// Person is somebody the desk knows.
type Person struct {
	Name  string `json:"name"`
	Level Level  `json:"level"`
}

// Price returns what a visit costs, in cents.
func (p Person) Price() int {
	switch p.Level {
	case Trainer:
		return 0
	case Member:
		return 600
	default:
		return 1200
	}
}

// Load reads the file. The desk calls it once, in the morning.
func Load(path string) ([]Person, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var people []Person
	if err := json.Unmarshal(data, &people); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return people, nil
}

// Save replaces the file. The desk calls it after each change, with everybody
// it knows. A crash in the middle leaves the old file as it was.
func Save(path string, people []Person) error {
	data, err := json.Marshal(people)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".new", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}
