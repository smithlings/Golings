package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// header returns the comment block directly above the package clause, and
// where it starts and ends in lines. Build constraints and the "I AM NOT
// DONE" marker are not part of it.
func header(lines []string) (start, end int, ok bool) {
	end = slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "package ") })
	if end < 0 {
		return 0, 0, false
	}
	start = end
	for start > 0 {
		l := lines[start-1]
		if !strings.HasPrefix(l, "//") || strings.HasPrefix(l, "//go:") || l == "// I AM NOT DONE" {
			break
		}
		start--
	}
	return start, end, true
}

func fileHeader(path string) ([]string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	start, end, ok := header(lines)
	if !ok {
		return nil, false
	}
	return lines[start:end], true
}

// verifyHeaders checks that every solution file, and every stage reference
// copy of it, has the same header comment as the exercise file it solves.
// Headers are edited in exercises/ and copied over, so they drift apart
// without this check.
func verifyHeaders() error {
	checked, bad := 0, 0
	err := filepath.WalkDir("exercises", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		want, ok := fileHeader(path)
		if !ok || len(want) == 0 {
			return nil
		}
		rel, err := filepath.Rel("exercises", path)
		if err != nil {
			return err
		}
		sol := filepath.Join("solutions", rel)
		copies, _ := filepath.Glob(filepath.Join(filepath.Dir(sol), "testdata", "reference", "*", filepath.Base(sol)))
		for _, p := range append([]string{sol}, copies...) {
			got, ok := fileHeader(p)
			if !ok {
				continue
			}
			checked++
			if !slices.Equal(got, want) {
				bad++
				fmt.Printf("HEADER  %s differs from %s\n", p, path)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("\n%d solution files checked, %d with a header that differs from the exercise\n", checked, bad)
	if bad > 0 {
		return fmt.Errorf("%d solution headers differ: copy the exercise header across, without the marker line", bad)
	}
	return nil
}
