package lostbookings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Member is what the office knows about a member. The hall may not change it.
type Member struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Street string `json:"street"`
}

// ReadFeed reads the export of the office, a JSON array with all members.
// An empty array is an error: the hall has had members since 1974.
func ReadFeed(r io.Reader) ([]Member, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var members []Member
	if err := json.Unmarshal(data, &members); err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return nil, errors.New("no members in it")
	}
	for i, m := range members {
		if m.ID <= 0 || m.Name == "" {
			return nil, fmt.Errorf("entry %d has no id or no name", i+1)
		}
	}
	return members, nil
}
