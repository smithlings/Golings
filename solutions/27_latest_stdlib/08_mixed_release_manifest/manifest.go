// This exercise uses this chapter's Go 1.27 additions together with
// structs (chapter 06), errors (chapter 10) and JSON (chapter 08).
//
// A deploy tool receives image references, one per line, and writes a
// manifest:
//
//	{"id":"<uuid v7>","images":[{"name":"...","tag":"..."}],"skipped":[]}
//
// Done when: Build returns a Manifest whose ID is a new version 7 UUID
// (later manifests sort after earlier ones), whose Images hold an Image with the
// name and tag of each non-empty line (tag after the last ":" unless that colon is a
// registry port, "latest" when there is none), and whose Skipped holds every
// line containing a space. When anything was skipped, Build also returns an
// error wrapping ErrSkipped. Marshalled, an empty Skipped is [].
package manifest

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"uuid"
)

var ErrSkipped = errors.New("some references were skipped")

type Image struct {
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

type Manifest struct {
	ID      uuid.UUID `json:"id"`
	Images  []Image   `json:"images"`
	Skipped []string  `json:"skipped"`
}

// Build parses refs and returns the manifest as JSON.
func Build(refs []string) ([]byte, error) {
	m := Manifest{ID: uuid.NewV7()}
	for _, ref := range refs {
		switch {
		case ref == "":
			continue
		case strings.Contains(ref, " "):
			m.Skipped = append(m.Skipped, ref)
		default:
			m.Images = append(m.Images, parseImage(ref))
		}
	}
	data, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	if len(m.Skipped) > 0 {
		return data, fmt.Errorf("%w: %q", ErrSkipped, m.Skipped)
	}
	return data, nil
}

func parseImage(ref string) Image {
	name, tag, ok := strings.CutLast(ref, ":")
	if !ok || strings.Contains(tag, "/") {
		return Image{Name: ref, Tag: "latest"}
	}
	return Image{Name: name, Tag: tag}
}
