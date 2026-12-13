package semver

import "testing"

func TestParseCompare(t *testing.T) {
	a, err := Parse("v1.10.0")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Parse("v1.9.3")
	if err != nil {
		t.Fatal(err)
	}
	if (DefaultComparer{}).Compare(a, b) != 1 {
		t.Errorf("v1.10.0 should sort after v1.9.3")
	}
	if _, err := Parse("1.2"); err == nil {
		t.Errorf("Parse(%q) should fail", "1.2")
	}
}
