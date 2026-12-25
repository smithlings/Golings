package port

// A note on the checks in this file. They read your source code to look for
// one way of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and a check still rejects it, the check is at fault, not you. This kind of
// judgement is hard to grade by machine, and we are sorry for the trouble.
// To move on, comment out your version, copy ours from solutions/ at the
// same path, and compare the two. Seeing what we were going for, and where
// you disagree with it, is part of the lesson.

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestParseListen(t *testing.T) {
	tests := []struct {
		addr     string
		wantHost string
		wantPort int
		wantErr  error
	}{
		{"db:5432", "db", 5432, nil},
		{":8080", "", 8080, nil},
		{"cache:1", "cache", 1, nil},
		{"cache:65535", "cache", 65535, nil},
		{"db:0", "", 0, ErrOutOfRange},
		{"db:99999", "", 0, ErrOutOfRange},
		{"db:http", "", 0, strconv.ErrSyntax},
		{"db:", "", 0, strconv.ErrSyntax},
	}
	for _, tc := range tests {
		host, port, err := ParseListen(tc.addr)
		if !errors.Is(err, tc.wantErr) {
			t.Errorf("ParseListen(%q) error = %v, want one that errors.Is finds %v in. Formatting the cause with %%v keeps its text but not the error itself", tc.addr, err, tc.wantErr)
			continue
		}
		if host != tc.wantHost || port != tc.wantPort {
			t.Errorf("ParseListen(%q) = %q, %d, want %q, %d", tc.addr, host, port, tc.wantHost, tc.wantPort)
		}
	}
	if _, _, err := ParseListen("db"); err == nil {
		t.Error(`ParseListen("db") = nil error, want an error for the missing port`)
	}
}

// TestIdioms reads port.go and checks each string literal passed to
// errors.New or fmt.Errorf.
func TestIdioms(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "port.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 || !isCall(call, "errors", "New") && !isCall(call, "fmt", "Errorf") {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil || s == "" {
			return true
		}
		for _, problem := range problems(s) {
			t.Errorf("line %d: error string %q %s", fset.Position(lit.Pos()).Line, s, problem)
		}
		return true
	})
}

// TestErrorText looks at the errors themselves, wherever their text comes from.
func TestErrorText(t *testing.T) {
	texts := map[string]error{"ErrOutOfRange": ErrOutOfRange}
	for _, s := range []string{"0", "99999", "http", ""} {
		_, err := ParsePort(s)
		texts[fmt.Sprintf("the error from ParsePort(%q)", s)] = err
	}
	for _, addr := range []string{"db", "db:0", "db:http"} {
		_, _, err := ParseListen(addr)
		texts[fmt.Sprintf("the error from ParseListen(%q)", addr)] = err
	}
	for what, err := range texts {
		if err == nil {
			t.Errorf("%s is nil, want an error", what)
			continue
		}
		for _, problem := range problems(err.Error()) {
			t.Errorf("%s, %q, %s", what, err, problem)
		}
	}
}

// problems lists what is wrong with s as the text of an error.
func problems(s string) []string {
	var found []string
	first, size := utf8.DecodeRuneInString(s)
	second, _ := utf8.DecodeRuneInString(s[size:])
	if unicode.IsUpper(first) && unicode.IsLower(second) {
		found = append(found, "starts with a capital letter, but it will be read after a colon in a longer message")
	}
	if last, _ := utf8.DecodeLastRuneInString(s); strings.ContainsRune(".!?:\n", last) {
		found = append(found, fmt.Sprintf("ends with %q, so a wrapped message gets punctuation in the middle", last))
	}
	if strings.Contains(strings.ToLower(s), "failed to") {
		found = append(found, `says "failed to". Every layer that wraps it would say the same, and an error already means something failed`)
	}
	return found
}

func isCall(call *ast.CallExpr, pkg, name string) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}
