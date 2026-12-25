// Wrong: a text of 201 words takes more than one minute.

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
}

// Label adds the reading time to one entry.
func Label(data []byte) ([]byte, error) {
	var e Entry
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	if e.Title == "" {
		return nil, errors.New("label: the entry has no title")
	}
	e.Minutes = len(strings.Fields(e.Text)) / 200
	if e.Minutes > 10 && !slices.Contains(e.Tags, "long") {
		e.Tags = append(e.Tags, "long")
	}
	return json.Marshal(e)
}
