// Sound: a struct in which minutes may be anything, because its old value does not matter.

package feedentries

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

type entry struct {
	Title   string   `json:"title"`
	Text    string   `json:"text"`
	Tags    []string `json:"tags"`
	Minutes any      `json:"minutes"`
}

func Label(data []byte) ([]byte, error) {
	var e entry
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, err
	}
	if e.Title == "" {
		return nil, errors.New("no title")
	}
	m := (len(strings.Fields(e.Text)) + 199) / 200
	if m > 10 && !slices.Contains(e.Tags, "long") {
		e.Tags = append(e.Tags, "long")
	}
	e.Minutes = m
	return json.Marshal(e)
}
