package minimiserepro

import (
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const maxLines = 25

// orders returns n valid order lines with distinct IDs.
func orders(n int) []string {
	lines := make([]string, n)
	for i := range n {
		lines[i] = fmt.Sprintf("%d,Customer %d,%d", 1000+i, i, 100*(i+1))
	}
	return lines
}

// TestReproductionStillFails passes while the bug is alive: every batch is
// the same as the last one, though the input had different IDs in each.
func TestReproductionStillFails(t *testing.T) {
	for _, tc := range []struct{ n, size int }{{4, 2}, {6, 3}, {9, 3}, {10, 5}} {
		got := Export(orders(tc.n), tc.size)
		alive := len(got) == tc.n/tc.size
		for _, b := range got {
			alive = alive && len(b) == tc.size && slices.Equal(b, got[len(got)-1])
		}
		if !alive {
			t.Errorf("%d orders in batches of %d: the bug is gone, Export returned %q. The last cut removed or changed part of the cause: undo it and cut something else",
				tc.n, tc.size, got)
		}
	}
}

// TestReproductionIsSmall counts the lines that hold code, not comments.
func TestReproductionIsSmall(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		total += codeLines(src)
	}
	if total > maxLines {
		t.Errorf("%d lines of code, want %d or fewer. Keep cutting, one piece at a time, and rerun after each cut", total, maxLines)
	}
}

func codeLines(src []byte) int {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(file, src, nil, 0)
	lines := make(map[int]bool)
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON && lit == "\n" {
			continue // inserted by the scanner at a line end
		}
		lines[file.Line(pos)] = true
	}
	return len(lines)
}
