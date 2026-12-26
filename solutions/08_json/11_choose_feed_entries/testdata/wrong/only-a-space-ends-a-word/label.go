// Wrong: words on both sides of a line break count as one.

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
	m := (count(e.Text) + 199) / 200
	if m > 10 && !slices.Contains(e.Tags, "long") {
		e.Tags = append(e.Tags, "long")
	}
	e.Minutes = m
	return json.Marshal(e)
}
func count(s string) int {
	if s == "" {
		return 0
	}
	return len(strings.Split(s, " "))
}
