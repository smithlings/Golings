// I AM NOT DONE

// This exercise uses this chapter's Go 1.27 additions together with
// structs (chapter 06), errors (chapter 10) and JSON (chapter 08).
//
// A deploy tool receives image references, one per line, and writes a
// manifest:
//
//	{"id":"<uuid v7>","images":[{"name":"...","tag":"..."}],"skipped":[]}
//
// Done when:
//
//   - Build returns a Manifest whose ID is a new version 7 UUID. Later
//     manifests sort after earlier ones.
//   - Images holds an Image with the name and tag of each line that is not
//     empty.
//   - The tag is what follows the last ":", unless that colon belongs to a
//     registry port. Without a tag it is "latest".
//   - Skipped holds every line that contains a space. If there are any, Build
//     also returns an error wrapping ErrSkipped.
//   - Marshalled, an empty Skipped is [].
package manifest

import (
	"errors"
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
	return nil, nil
}
