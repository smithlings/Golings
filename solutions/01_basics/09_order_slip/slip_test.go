package orderslip

// A note on TestNamesOutside. It reads your source code to look for one
// way of writing it, and code rarely has only one right answer: good programmers disagree
// about style all the time. If your version is correct and a check still rejects
// it, the check is at fault, not you. This kind of judgement is hard to grade by
// machine, and we are sorry for the trouble. To move on, comment out your version,
// copy ours from solutions/ at the same path, and compare the two. Seeing what we
// were going for, and where you disagree with it, is part of the lesson.

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const hinges = "ORDER SLIP\nitem:   hinges\npieces: 4\nweight: 26.4 kg\n"
const lamps = "ORDER SLIP\nitem:   desk lamps\npieces: 20\nweight: 49.0 kg\n"

func check(t *testing.T, item, count, gramsEach, want string) {
	t.Helper()
	got, err := Slip(item, count, gramsEach)
	if err != nil {
		t.Fatalf("Slip(%q, %q, %q) returned the error %v", item, count, gramsEach, err)
	}
	if got != want {
		t.Fatalf("Slip(%q, %q, %q) returned\n%s\nwant\n%s", item, count, gramsEach, got, want)
	}
}

func TestTwoOrders(t *testing.T) {
	check(t, "hinges", "4", "350", hinges)
	check(t, "desk lamps", "20", "1200", lamps)
	check(t, "hinges", "4", "350", hinges)
}

func TestItemOnOneLine(t *testing.T) {
	check(t, "desk\nlamps", "20", "1200", lamps)
}

func TestBadNumbers(t *testing.T) {
	if ErrPieces == nil || ErrWeight == nil {
		t.Fatal("ErrPieces or ErrWeight is nil, and a nil error says that all went well. Give both a text with errors.New")
	}
	for _, order := range []struct {
		count, gramsEach string
		want             error
		name             string
	}{
		{"four", "350", ErrPieces, "ErrPieces"},
		{"", "350", ErrPieces, "ErrPieces"},
		{"4", "light", ErrWeight, "ErrWeight"},
		{"4", "", ErrWeight, "ErrWeight"},
	} {
		got, err := Slip("hinges", order.count, order.gramsEach)
		if got != "" || !errors.Is(err, order.want) {
			t.Errorf("Slip(%q, %q, %q) returned the text %q and the error %v; want no text and %s", "hinges", order.count, order.gramsEach, got, err, order.name)
		}
	}
	// The order after a bad one is not affected by it.
	check(t, "hinges", "4", "350", hinges)
}

// The scales send an int64, so this line needs the kilos that was there.
var _ func(grams int64) string = kilos

// outside returns the variables that are declared outside the functions, without oneLine
// and the two errors.
func outside(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			group, ok := d.(*ast.GenDecl)
			if !ok || group.Tok != token.VAR {
				continue
			}
			for _, line := range group.Specs {
				for _, id := range line.(*ast.ValueSpec).Names {
					if id.Name != "oneLine" && id.Name != "ErrPieces" && id.Name != "ErrWeight" {
						names = append(names, id.Name)
					}
				}
			}
		}
	}
	return names
}

func TestNamesOutside(t *testing.T) {
	if names := outside(t); len(names) > 0 {
		t.Errorf("variables outside the functions: %s. All orders share them. A value that never changes is a const, and what belongs to one order stands inside the function. Only oneLine and the two errors stay: Go has no const for such values", strings.Join(names, ", "))
	}
}

// Eight printers ask for slips at the same time.
func TestAtTheSameTime(t *testing.T) {
	if len(outside(t)) > 0 {
		t.Skip("TestNamesOutside comes first")
	}
	var printers sync.WaitGroup
	var first sync.Once // one report is enough
	for i := range 8 {
		printers.Go(func() {
			item, count, gramsEach, want := "hinges", "4", "350", hinges
			if i%2 == 1 {
				item, count, gramsEach, want = "desk lamps", "20", "1200", lamps
			}
			for range 100 {
				got, err := Slip(item, count, gramsEach)
				if err != nil || got != want {
					first.Do(func() {
						t.Errorf("with other orders at the same time, Slip(%q, %q, %q) = %q, %v; want %q", item, count, gramsEach, got, err, want)
					})
					return
				}
			}
		})
	}
	printers.Wait()
}
