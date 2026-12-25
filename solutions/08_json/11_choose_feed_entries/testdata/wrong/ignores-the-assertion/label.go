// Wrong: an entry whose tags are a text loses them, and nobody hears of it.

package feedentries

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Label adds the reading time to one entry.
func Label(data []byte) ([]byte, error) {
	var entry map[string]any
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	title, ok := entry["title"].(string)
	if !ok || title == "" {
		return nil, errors.New("label: the entry has no title")
	}
	text, ok := entry["text"].(string)
	if !ok {
		return nil, errors.New("label: text is not a string")
	}
	tags, _ := entry["tags"].([]any)

	minutes := (len(strings.Fields(text)) + 199) / 200
	if minutes > 10 && !slices.Contains(tags, any("long")) {
		tags = append(tags, "long")
	}
	entry["tags"] = tags
	entry["minutes"] = minutes
	return json.Marshal(entry)
}
