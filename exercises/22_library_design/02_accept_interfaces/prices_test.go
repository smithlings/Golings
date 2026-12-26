package acceptinterfaces

// A note on the checks in this file. They read your source code to look for
// one way of writing it, and code rarely has only one right answer: good
// programmers disagree about style all the time. If your version is correct
// and a check still rejects it, the check is at fault, not you. This kind of
// judgement is hard to grade by machine, and we are sorry for the trouble.
// To move on, comment out your version, copy ours from solutions/ at the
// same path, and compare the two. Seeing what we were going for, and where
// you disagree with it, is part of the lesson.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"
)

func TestLoadFromAnyReader(t *testing.T) {
	// A test should not need a file on disk. If this does not compile,
	// Load still asks for more than it uses: it only ever reads from its
	// argument, and io.Reader is the interface with just that method.
	list, err := Load(strings.NewReader("MUG-01,1250\nTEE-XL,2400\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	// Len is not on Catalog. If this does not compile, Load hides the
	// type it really builds; return *PriceList and the caller gets Len.
	if got := list.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
	if c, ok := list.Price("TEE-XL"); !ok || c != 2400 {
		t.Errorf(`Price("TEE-XL") = %d, %v, want 2400, true`, c, ok)
	}
}

func TestLoadReturnsConcreteType(t *testing.T) {
	if result := reflect.TypeOf(Load).Out(0); result.Kind() == reflect.Interface {
		t.Errorf("Load returns %v, an interface, want the type it builds: callers see only the methods an interface lists, exported or not", result)
	}
}

func TestLoadBadLine(t *testing.T) {
	if _, err := Load(strings.NewReader("MUG-01 1250\n")); err == nil {
		t.Errorf("Load accepted a line without a comma")
	}
}

// The caller declares the interface it needs. *PriceList satisfies it
// without the library knowing.
type pricer interface {
	Price(sku string) (int, bool)
}

var _ pricer = (*PriceList)(nil)

func TestNoLibraryInterface(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "prices.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		if _, isIface := ts.Type.(*ast.InterfaceType); isIface && ts.Name.IsExported() {
			t.Errorf("prices.go exports interface %s with one implementation: callers define the interfaces they need, and returning an interface hides the rest of the value from them", ts.Name.Name)
		}
		return true
	})
}
