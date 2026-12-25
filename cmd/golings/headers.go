package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/smithlings/golings/internal/predict"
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

// closingProblem says what is wrong with the last question of a PREDICT.md or
// CHOOSE.md. The runner knows it only word for word.
func closingProblem(doc string) string {
	for _, s := range predict.Parse(doc) {
		if predict.LooksLikeSubmit(s.Question) {
			return fmt.Sprintf("the closing line is %q, want %q", s.Question, predict.Submit)
		}
	}
	return ""
}

// verifyHeaders checks that every solution file, and every stage reference
// copy of it, has the same header comment as the exercise file it solves.
// Headers are edited in exercises/ and copied over, so they drift apart
// without this check.
func verifyHeaders(only string) error {
	dirs, err := exercisesIn("exercises", only)
	if err != nil {
		return err
	}
	checked, bad := 0, 0
	for _, dir := range dirs {
		if !hasBrief(dir) {
			continue
		}
		checked++
		if briefDiffers(dir) {
			bad++
			fmt.Printf("HEADER  the BRIEF.md of %s differs between exercises/ and solutions/\n", name(dir))
		}
	}
	for _, dir := range dirs {
		for _, path := range []string{filepath.Join(dir, "PREDICT.md"), filepath.Join("solutions", name(dir), "PREDICT.md"), filepath.Join(dir, "CHOOSE.md")} {
			if last := closingProblem(readText(path)); last != "" {
				bad++
				fmt.Printf("HEADER  %s: %s\n", filepath.ToSlash(path), last)
			}
		}
	}
	err = filepath.WalkDir("exercises", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || !strings.HasPrefix(name(filepath.Dir(path)), only) {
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
		return fmt.Errorf("%d solution headers differ: copy the exercise header across, without the marker line, and end each PREDICT.md with the same words", bad)
	}
	return nil
}
