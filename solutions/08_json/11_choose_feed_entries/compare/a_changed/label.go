package feedentries

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Label adds the reading time to one of our own entries.
func Label(data []byte) ([]byte, error) { return LabelFrom("", data) }

// LabelFrom does the same for an entry of a partner, and says where it is from.
func LabelFrom(partner string, data []byte) ([]byte, error) {
	// A json.RawMessage is a piece of JSON that is left as it is.
	var entry map[string]json.RawMessage
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	var title, text string
	var tags []string
	// errors.Join makes one error of several, and nil if all of them are nil.
	if err := errors.Join(
		get(entry, "title", &title),
		get(entry, "text", &text),
		get(entry, "tags", &tags),
	); err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	if title == "" {
		return nil, errors.New("label: the entry has no title")
	}

	minutes := (len(strings.Fields(text)) + 199) / 200
	if minutes > 10 && !slices.Contains(tags, "long") {
		tags = append(tags, "long")
	}
	if err := errors.Join(set(entry, "tags", tags), set(entry, "minutes", minutes)); err != nil {
		return nil, fmt.Errorf("label: %w", err)
	}
	if partner != "" {
		if err := set(entry, "partner", partner); err != nil {
			return nil, fmt.Errorf("label: %w", err)
		}
	}
	return json.Marshal(entry)
}

// get decodes one field into value. A missing field leaves value alone.
func get(entry map[string]json.RawMessage, name string, value any) error {
	data, ok := entry[name]
	if !ok {
		return nil
	}
	if err := json.Unmarshal(data, value); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func set(entry map[string]json.RawMessage, name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	entry[name] = data
	return nil
}
