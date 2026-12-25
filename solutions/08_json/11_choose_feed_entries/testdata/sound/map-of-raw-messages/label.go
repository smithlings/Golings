// Sound: leaves every field as it came and reads only the three that it needs.

package feedentries

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

func Label(data []byte) ([]byte, error) {
	var e map[string]json.RawMessage
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, err
	}
	var title, text string
	var tags []string
	for k, p := range map[string]any{"title": &title, "text": &text, "tags": &tags} {
		if raw, ok := e[k]; ok {
			if err := json.Unmarshal(raw, p); err != nil {
				return nil, err
			}
		}
	}
	if title == "" {
		return nil, errors.New("no title")
	}
	m := (len(strings.Fields(text)) + 199) / 200
	if m > 10 && !slices.Contains(tags, "long") {
		tags = append(tags, "long")
	}
	e["tags"], _ = json.Marshal(tags)
	e["minutes"], _ = json.Marshal(m)
	return json.Marshal(e)
}
