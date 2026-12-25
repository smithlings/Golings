// Package linediff counts how many lines changed between two versions of a
// set of files. The runner uses it to show what each stage of a staged
// exercise cost the learner, next to what it cost the reference solution.
package linediff

import (
	"maps"
	"slices"
	"strings"
)

// Stats is the size of a change.
type Stats struct {
	Added   int
	Removed int
	Files   int // files with at least one added or removed line
}

// Line is one line of a change: kept (' '), added ('+') or removed ('-').
type Line struct {
	Op   byte
	Text string
}

// All returns every line of a and b in order, using a longest common
// subsequence of lines. The inputs are small source files, so the quadratic
// table is fine. In each changed block the removed lines come first.
func All(a, b string) []Line {
	x, y := split(a), split(b)
	// lcs[i][j] is the LCS length of x[i:] and y[j:].
	lcs := make([][]int, len(x)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(y)+1)
	}
	for i := len(x) - 1; i >= 0; i-- {
		for j := len(y) - 1; j >= 0; j-- {
			if x[i] == y[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out, added []Line
	i, j := 0, 0
	for i < len(x) || j < len(y) {
		switch {
		case i < len(x) && j < len(y) && x[i] == y[j]:
			out = append(append(out, added...), Line{' ', x[i]})
			added = nil
			i, j = i+1, j+1
		case i < len(x) && (j == len(y) || lcs[i+1][j] >= lcs[i][j+1]):
			out = append(out, Line{'-', x[i]})
			i++
		default:
			added = append(added, Line{'+', y[j]})
			j++
		}
	}
	return append(out, added...)
}

// Lines returns the number of lines added and removed to turn a into b.
func Lines(a, b string) (added, removed int) {
	for _, l := range All(a, b) {
		switch l.Op {
		case '+':
			added++
		case '-':
			removed++
		}
	}
	return added, removed
}

// Diff returns the lines removed from a, prefixed "- ", and the lines added
// in b, prefixed "+ ", in the order they appear.
func Diff(a, b string) []string {
	var out []string
	for _, l := range All(a, b) {
		if l.Op != ' ' {
			out = append(out, string(l.Op)+" "+l.Text)
		}
	}
	return out
}

// CodeOnly drops blank lines and lines that hold only a // comment, so that
// comments and spacing do not count as cost.
func CodeOnly(s string) string {
	var b strings.Builder
	for line := range strings.Lines(s) {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}
		b.WriteString(strings.TrimRight(line, "\r\n"))
		b.WriteString("\n")
	}
	return b.String()
}

// Files compares two sets of files, keyed by name. A file missing from one
// side counts as empty there.
func Files(a, b map[string]string) Stats {
	var s Stats
	names := slices.Sorted(maps.Keys(a))
	for name := range maps.Keys(b) {
		if _, ok := a[name]; !ok {
			names = append(names, name)
		}
	}
	for _, name := range names {
		added, removed := Lines(a[name], b[name])
		s.Added += added
		s.Removed += removed
		if added+removed > 0 {
			s.Files++
		}
	}
	return s
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), "\n")
}
