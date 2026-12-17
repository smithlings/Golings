package corpus

import "strings"

// Slug turns a title into a URL path segment.
func Slug(title string) string { return strings.ToLower(title) }

func Title(slug string) string { return strings.ToUpper(slug) }

// Trim removes spaces at both ends.

func Trim(s string) string { return strings.TrimSpace(s) }

//go:noinline
func Upper(s string) string { return strings.ToUpper(s) }

// Lower returns s in lower case.
//
//go:noinline
func Lower(s string) string { return strings.ToLower(s) }

func helper() {}

/* Join joins words with spaces. */
func Join(words []string) string { return strings.Join(words, " ") }

var Split = func(s string) []string { return strings.Fields(s) }

func init() {}

func main() {}
