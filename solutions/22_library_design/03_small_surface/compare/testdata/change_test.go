package slug

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"slices"
	"testing"
	"unicode/utf8"
)

func TestMakeShort(t *testing.T) {
	tests := []struct{ title, want string }{
		{"Go 1.27 Released!", "go-1-27-released"},
		{"  Hello,   World  ", "hello-world"},
		{"Crème brûlée recipe", "crème-brûlée-recipe"},
		{"---", ""},
		{"日本語のタイトル", "日本語のタイトル"},
	}
	for _, tt := range tests {
		if got := Make(tt.title); got != tt.want {
			t.Errorf("Make(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}

func TestMakeLimit(t *testing.T) {
	tests := []struct{ title, want string }{
		{"The Go Programming Language, Second Edition", "the-go-programming-language-se"},
		{"aaaaaaaaaaaaaa bbbbbbbbbbbbbb cc", "aaaaaaaaaaaaaa-bbbbbbbbbbbbbb"},
		{"Go言語で作るウェブアプリケーション入門", "go言語で作るウェブア"},
		{"東京・大阪・名古屋・札幌・福岡・那覇", "東京-大阪-名古屋-札幌"},
		{"Go 1.27 リリースノートの要約と移行ガイド", "go-1-27-リリースノート"},
	}
	for _, tt := range tests {
		got := Make(tt.title)
		if !utf8.ValidString(got) {
			t.Errorf("Make(%q) = %q, which cuts a character in half", tt.title, got)
			continue
		}
		if got != tt.want {
			t.Errorf("Make(%q) = %q (%d bytes), want %q", tt.title, got, len(got), tt.want)
		}
	}
}

func TestExportedSurface(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "slug.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{f}, "example.com/slug")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, v := range slices.Concat(pkg.Consts, pkg.Vars) {
		names = append(names, v.Names...)
	}
	for _, fn := range pkg.Funcs {
		names = append(names, fn.Name)
	}
	for _, ty := range pkg.Types {
		names = append(names, ty.Name)
	}
	slices.Sort(names)
	if want := []string{"Make"}; !slices.Equal(names, want) {
		t.Errorf("slug.go exports %v, want %v", names, want)
	}
}
