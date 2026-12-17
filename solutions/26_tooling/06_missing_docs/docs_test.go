package missingdocs

import (
	"slices"
	"testing"
)

// why explains, for the cases people most often get wrong, why a function
// does or does not belong in the result.
var why = map[string]string{
	"funcs.go:Trim":         "A blank line separates its comment from the func, so fn.Doc is nil",
	"funcs.go:Upper":        "Its only comment is the directive //go:noinline. fn.Doc holds it, but it is not documentation, and fn.Doc.Text() leaves directives out",
	"funcs.go:Lower":        "It has a doc comment as well as a directive",
	"funcs.go:Join":         "A /* */ comment is a doc comment too",
	"funcs.go:helper":       "It is unexported, so go doc does not show it",
	"funcs.go:init":         "The init function is unexported and cannot be called",
	"funcs.go:main":         "The main function is unexported",
	"funcs_test.go:Fixture": "Test files are not part of the package's documentation",
	"list.go:List.Push":     "A method on a generic type is still a method on List",
	"store.go:Store.Len":    "A value receiver counts the same as a pointer receiver",
	"store.go:Store.lock":   "The method is unexported",
	"store.go:index.Add":    "Its receiver type index is unexported, so go doc never shows the method",
	"store.go:index.Keys":   "Its receiver type index is unexported, so go doc never shows the method",
}

func TestUndocumented(t *testing.T) {
	want := []string{
		"funcs.go:Title",
		"funcs.go:Trim",
		"funcs.go:Upper",
		"list.go:List.Push",
		"list.go:Pair.String",
		"store.go:Store.Get",
		"store.go:Store.Len",
	}
	got, err := Undocumented("testdata/corpus")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("missed %s: it is exported and has no doc comment. %s", w, why[w])
		}
	}
	for _, g := range got {
		if !slices.Contains(want, g) {
			t.Errorf("reported %s, which needs no doc comment or already has one. %s", g, why[g])
		}
	}
}
