// Package trees checks that a tree in the text is the tree on the disk.
package trees

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Check compares the files that name lists with the files below root. Two spaces
// at the start of a line stand for one directory.
func Check(t testing.TB, name, root string) {
	t.Helper()
	text, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var want, got, dirs []string
	for line := range strings.Lines(string(text)) {
		depth := (len(line) - len(strings.TrimLeft(line, " "))) / 2
		first := strings.Fields(line)[0]
		dirs = append(dirs[:depth], strings.TrimSuffix(first, "/"))
		if !strings.HasSuffix(first, "/") {
			want = append(want, strings.Join(dirs, "/"))
		}
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		got = append(got, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(want, got) {
		t.Errorf("%s lists %v, the disk has %v", name, want, got)
	}
}
