// I AM NOT DONE

// A newspaper writes its articles in one program and shows them in another. In between, Label
// adds how long an article takes to read. Both programs are ours, and an entry has only the
// four fields named below.
//
// Since last week some articles are missing on the site. The log says "tags is not a list".
//
// How Label handles the JSON is up to you.
//
// Done when: Label takes one entry as a JSON object and returns it as JSON again.
//
//   - minutes is the number of words in text, divided by 200 and rounded up. Spaces and
//     line breaks stand between words. An entry without a text has no words. An entry may
//     have a minutes already, which is a whole number, and Label replaces it.
//   - An entry with more than 10 minutes gets the tag "long" after its other tags, unless it
//     has that tag already.
//   - title, text and the other tags stay as they are. An entry has no tags when the field
//     is missing, null or an empty list, and all three are fine. Inside the list there is never a null.
//   - Without a title, with an empty one, or when title, text or tags has the wrong type,
//     Label returns an error. So it does for text that is not a JSON object.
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
	tags, ok := entry["tags"].([]any)
	if !ok {
		return nil, errors.New("label: tags is not a list")
	}

	minutes := (len(strings.Fields(text)) + 199) / 200
	if minutes > 10 && !slices.Contains(tags, any("long")) {
		tags = append(tags, "long")
	}
	entry["tags"] = tags
	entry["minutes"] = minutes
	return json.Marshal(entry)
}
