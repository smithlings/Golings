package feedentries

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Entry is one article on its way to the site.
type Entry struct {
	Title   string   `json:"title"`
	Text    string   `json:"text"`
	Tags    []string `json:"tags"`
	Minutes int      `json:"minutes"`
	Partner string   `json:"partner,omitempty"`
}

// Label adds the reading time to one of our own entries.
func Label(data []byte) ([]byte, error) { return LabelFrom("", data) }

// LabelFrom does the same for an entry of a partner, and says where it is from.
func LabelFrom(partner string, data []byte) ([]byte, error) {
	// A json.RawMessage is a piece of JSON that nobody looks into.
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	e, err := pick(all)
	if err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	if e.Title == "" {
		return nil, errors.New("label: the entry has no title")
	}
	e.Minutes = (len(strings.Fields(e.Text)) + 199) / 200
	if e.Minutes > 10 && !slices.Contains(e.Tags, "long") {
		e.Tags = append(e.Tags, "long")
	}
	if partner != "" {
		e.Partner = partner
	}
	known, err := json.Marshal(e)
	if err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	// Unmarshal adds to a map that already has entries, so all other fields stay.
	if err := json.Unmarshal(known, &all); err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	return json.Marshal(all)
}

// pick decodes the fields that Label needs. It takes them out first, because for a struct
// "Text" and "text" are the same field, and a partner may send both.
func pick(all map[string]json.RawMessage) (Entry, error) {
	ours := map[string]json.RawMessage{}
	for _, name := range []string{"title", "text", "tags"} {
		if data, ok := all[name]; ok {
			ours[name] = data
		}
	}
	var e Entry
	data, err := json.Marshal(ours)
	if err != nil {
		return e, err
	}
	err = json.Unmarshal(data, &e)
	return e, err
}
