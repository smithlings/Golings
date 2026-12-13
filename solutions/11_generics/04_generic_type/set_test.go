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
