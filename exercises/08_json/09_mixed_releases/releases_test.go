package releases

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"strings"
	"testing"
)

const input = `[
	{"tag_name": "v1.3.0-rc1", "draft": true, "assets": [
		{"name": "app_linux.tar.gz", "download_count": 5}
	]},
	{"tag_name": "v1.2.0", "draft": false, "assets": [
		{"name": "app_linux.tar.gz", "download_count": 120},
		{"name": "app_darwin.tar.gz", "download_count": 80},
		{"name": "checksums.txt", "download_count": 300}
	]},
	{"tag_name": "v1.1.0", "draft": false, "assets": [
		{"name": "app_linux.tar.gz", "download_count": 41}
	]}
]`

func TestDownloads(t *testing.T) {
	got, err := Downloads(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Downloads returned %v", err)
	}
	want := map[string]int{"v1.2.0": 200, "v1.1.0": 41}
	if !maps.Equal(got, want) {
		t.Errorf("Downloads = %v, want %v (no drafts, only .tar.gz assets)", got, want)
	}
}

func TestDownloadsErrors(t *testing.T) {
	for _, bad := range []string{`[{"tag_name": 1}]`, `[{"tag_name": "v1"`, `{}`} {
		if got, err := Downloads(strings.NewReader(bad)); err == nil {
			t.Errorf("Downloads(%s) = %v, nil; want an error", bad, got)
		}
	}
}

// A note on the check below. It reads your source code to look for one way
// of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and the check still rejects it, the check is at fault, not you. This kind
// of judgement is hard to grade by machine, and we are sorry for the
// trouble. To move on, comment out your version, copy ours from solutions/
// at the same path, and compare the two. Seeing what we were going for, and
// where you disagree with it, is part of the lesson.

// TestTypeWithoutName reads releases.go and looks for a struct type without a name.
func TestTypeWithoutName(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "releases.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	named := map[ast.Expr]bool{}
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.TypeSpec:
			named[n.Type] = true
		case *ast.StructType:
			found = found || !named[n]
		}
		return true
	})
	if !found {
		t.Error("every struct type has a name. Write one where it is used, as in: var page struct { ... }")
	}
}
