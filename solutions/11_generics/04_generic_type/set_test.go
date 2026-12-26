package set

import "testing"

func TestStrings(t *testing.T) {
	tags := NewSet("go", "cli")
	tags.Add("go")
	tags.Add("testing")
	if tags.Len() != 3 || !tags.Has("testing") || tags.Has("rust") {
		t.Errorf("tags has %d items, want 3: go, cli, testing", tags.Len())
	}
}

func TestInts(t *testing.T) {
	ports := NewSet[int]()
	ports.Add(443)
	if !ports.Has(443) || ports.Has(80) {
		t.Errorf("ports should hold 443 and not 80")
	}
}

func TestZeroValue(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Add on a Set declared with var: %v. Nobody has called make for its map", r)
		}
	}()
	var seen Set[string]
	if seen.Len() != 0 || seen.Has("go") {
		t.Errorf("a new Set has %d items, want 0", seen.Len())
	}
	seen.Add("go")
	if seen.Len() != 1 || !seen.Has("go") {
		t.Errorf("after Add(go) the Set has %d items, want 1", seen.Len())
	}
}

func TestUnionWithEmptySet(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Union with an empty Set, or Add to its result: %v. A Set declared with var has a nil map, and a copy of a nil map is nil too", r)
		}
	}()
	for _, tt := range []struct {
		name        string
		mine, yours *Set[string]
		want        int
	}{
		{"{go}.Union(empty)", NewSet("go"), new(Set[string]), 1},
		{"empty.Union({go})", new(Set[string]), NewSet("go"), 1},
		{"empty.Union(empty)", new(Set[string]), new(Set[string]), 0},
	} {
		mine, yours := tt.mine.Len(), tt.yours.Len()
		all := tt.mine.Union(tt.yours)
		if all.Len() != tt.want {
			t.Errorf("%s has %d items, want %d", tt.name, all.Len(), tt.want)
		}
		all.Add("new")
		if !all.Has("new") || tt.mine.Len() != mine || tt.yours.Len() != yours {
			t.Errorf("%s, then Add to the result: the two sets have %d and %d items, want %d and %d as before. The result must be a new Set, also when there is nothing to add", tt.name, tt.mine.Len(), tt.yours.Len(), mine, yours)
		}
	}
}

func TestUnion(t *testing.T) {
	mine, yours := NewSet("go", "cli"), NewSet("go", "sql", "web")
	all := mine.Union(yours)
	for _, tag := range []string{"go", "cli", "sql", "web"} {
		if !all.Has(tag) {
			t.Errorf("the union has no %q", tag)
		}
	}
	if all.Len() != 4 {
		t.Errorf("the union of {go cli} and {go sql web} has %d items, want 4", all.Len())
	}
	all.Add("new")
	if mine.Len() != 2 || yours.Len() != 3 || mine.Has("new") || yours.Has("new") {
		t.Errorf("after Union and an Add to the result, the two sets have %d and %d items, want 2 and 3 as before", mine.Len(), yours.Len())
	}
}
