// Wrong: copies the two strings one can see in the Entry. The strings inside Tags hold the file as well.

package archive

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
)

// ErrNoHead means that a file does not begin with a title, an author and tags.
var ErrNoHead = errors.New("the file must begin with a line for the title, the author and the tags")

// Entry is what the search page needs to know about a text.
type Entry struct {
	Title  string
	Author string
	Tags   []string
	Words  int // how many different words the text has
}

// Archive has an Entry for each text that was uploaded.
type Archive struct {
	save func(title, text string) error

	mu      sync.Mutex
	entries []Entry
}

// New returns an empty Archive. save puts a text on the disk.
func New(save func(title, text string) error) *Archive {
	return &Archive{save: save}
}

// Upload takes a text file: the title, the author and the tags, with a line for each, and
// then the text.
func (a *Archive) Upload(r io.Reader) (Entry, error) {
	file, err := readText(r)
	if err != nil {
		return Entry{}, fmt.Errorf("upload: %w", err)
	}
	e, text, err := split(file)
	if err != nil {
		return Entry{}, fmt.Errorf("upload: %w", err)
	}
	e.Words = differentWords(text)
	if err := a.save(e.Title, text); err != nil {
		return Entry{}, fmt.Errorf("upload %s: %w", e.Title, err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = append(a.entries, e)
	return e, nil
}

// Entries returns all entries, the oldest first.
func (a *Archive) Entries() []Entry {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.entries)
}

func readText(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// split takes a file apart into the lines at its head and the text.
func split(file string) (Entry, string, error) {
	lines := strings.SplitN(file, "\n", 4)
	if len(lines) < 4 {
		return Entry{}, "", ErrNoHead
	}
	var tags []string
	for tag := range strings.SplitSeq(lines[2], ",") {
		tags = append(tags, strings.TrimSpace(tag))
	}
	return Entry{
		Title:  strings.Clone(lines[0]),
		Author: strings.Clone(lines[1]),
		Tags:   tags,
	}, lines[3], nil
}

func differentWords(text string) int {
	seen := make(map[string]bool)
	for _, word := range strings.Fields(strings.ToLower(text)) {
		seen[word] = true
	}
	return len(seen)
}
