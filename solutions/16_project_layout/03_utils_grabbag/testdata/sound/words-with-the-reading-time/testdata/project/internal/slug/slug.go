// Sound: Words is with the reading time, because counting words is what that package does, and slug imports it.

// Package slug turns titles into URL path segments.
package slug

import (
	"strings"

	"github.com/acme/blog/internal/readtime"
)

// Make lower-cases title and joins its words with hyphens.
func Make(title string) string {
	return strings.Join(readtime.Words(strings.ToLower(title)), "-")
}
