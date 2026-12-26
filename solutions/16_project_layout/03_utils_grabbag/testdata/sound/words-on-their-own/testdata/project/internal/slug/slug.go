// Package slug turns titles into URL path segments.
package slug

import (
	"strings"

	"github.com/acme/blog/internal/text"
)

// Make lower-cases title and joins its words with hyphens.
func Make(title string) string {
	return strings.Join(text.Words(strings.ToLower(title)), "-")
}
