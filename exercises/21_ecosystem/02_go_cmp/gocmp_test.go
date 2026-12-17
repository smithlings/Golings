package gocmp

import (
	"strings"
	"testing"
	"time"
)

func profile() Profile {
	return Profile{
		Handle:    "ada",
		Name:      "Ada Lovelace",
		Tags:      []string{"math"},
		Settings:  map[string]string{"theme": "dark"},
		UpdatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func TestSameIgnoresUpdatedAt(t *testing.T) {
	a, b := profile(), profile()
	b.UpdatedAt = b.UpdatedAt.Add(time.Hour)
	if !Same(a, b) {
		t.Errorf("profiles that differ only in UpdatedAt should be the same: DeepEqual has no way to ignore a field (cmpopts.IgnoreFields)")
	}
}

func TestSameEmptyIsNil(t *testing.T) {
	a, b := profile(), profile()
	a.Tags, b.Tags = nil, []string{}
	a.Settings, b.Settings = map[string]string{}, nil
	if !Same(a, b) {
		t.Errorf("nil and empty Tags/Settings should compare equal: reflect.DeepEqual treats a nil slice or map as different from an empty one (cmpopts.EquateEmpty)")
	}
}

func TestSameRealDifference(t *testing.T) {
	a, b := profile(), profile()
	b.Tags = []string{"math", "poetry"}
	if Same(a, b) {
		t.Errorf("profiles with different Tags reported as the same")
	}
}

func TestDiff(t *testing.T) {
	a, b := profile(), profile()
	b.UpdatedAt = time.Now()
	if d := Diff(a, b); d != "" {
		t.Errorf("Diff of equal profiles = %q, want \"\"", d)
	}
	b.Name = "Augusta Ada King"
	d := Diff(a, b)
	if !strings.Contains(d, `"Ada Lovelace"`) || !strings.Contains(d, `"Augusta Ada King"`) {
		t.Errorf("Diff should be a cmp.Diff report showing both names, got:\n%s", d)
	}
}
