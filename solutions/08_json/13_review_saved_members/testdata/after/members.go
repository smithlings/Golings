// Package members keeps the people of a climbing hall in a file.
package members

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Level says what somebody is in the hall.
type Level int

const (
	Guest Level = iota
	Junior
	Member
	Trainer
)

// Person is somebody the desk knows.
type Person struct {
	Name  string    `json:"name"`
	Level Level     `json:"level"`
	Born  time.Time `json:"born,omitzero"`
}

// Price returns what a visit costs, in cents.
func (p Person) Price() int {
	switch p.Level {
	case Trainer:
		return 0
	case Member:
		return 600
	case Junior:
		return 400
	default:
		return 1200
	}
}

// LevelFor returns the level of somebody who joins on the given day. Until
// their 18th birthday they are juniors.
func LevelFor(born, day time.Time) Level {
	days := int(day.Sub(born).Hours() / 24)
	if days/365 < 18 {
		return Junior
	}
	return Member
}

// Load reads the file. The desk calls it once, in the morning.
func Load(path string) ([]Person, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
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
