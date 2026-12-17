package choose

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPick(t *testing.T) {
	tests := []struct{ answer, want string }{
		{"A", "A"},
		{"b", "B"},
		{"  B, because it is one loop", "B"},
		{"**A**", "A"},
		{"A.", "A"},
		{"Neither", ""},
		{"", ""},
		{"AB", ""},
		{"Both A and B", ""},
	}
	for _, tt := range tests {
		if got := Pick(tt.answer); got != tt.want {
			t.Errorf("Pick(%q) = %q, want %q", tt.answer, got, tt.want)
		}
	}
}

func TestRead(t *testing.T) {
	tests := []struct {
		name      string
		doc       string
		open      []string
		badPick   bool
		ready     bool
		reflected bool
	}{
		{"shipped", "intro\n## Which?\n\n## Why?\n", []string{"Which?", "Why?"}, false, false, false},
		{"pick only", "## Which?\nA\n## Why?\n", []string{"Why?"}, false, false, false},
		{"bad pick", "## Which?\nmaybe\n## Why?\nno idea\n", nil, true, false, false},
		{"chosen", "## Which?\nB\n## Why?\none loop\n", nil, false, true, false},
		{"reflect empty", "## Which?\nB\n## Why?\nx\n## " + Reflect + "\n\n", nil, false, true, false},
		{"reflected", "## Which?\nB\n## Why?\nx\n## " + Reflect + "\nA\n", nil, false, true, true},
	}
	for _, tt := range tests {
		s := Read(tt.doc)
		if !slices.Equal(s.Open, tt.open) || s.BadPick != tt.badPick || s.Ready() != tt.ready || s.Reflected != tt.reflected {
			t.Errorf("%s: Read = %+v (ready %v), want open %v badPick %v ready %v reflected %v",
				tt.name, s, s.Ready(), tt.open, tt.badPick, tt.ready, tt.reflected)
		}
	}
}

func TestOrder(t *testing.T) {
	o := NewOrder(true)
	if o.Dir("A") != "b" || o.Dir("B") != "a" {
		t.Errorf("swapped order shows A=%s B=%s, want A=b B=a", o.Dir("A"), o.Dir("B"))
	}
	o = NewOrder(false)
	if o.Dir("A") != "a" || o.Dir("B") != "b" {
		t.Errorf("plain order shows A=%s B=%s, want A=a B=b", o.Dir("A"), o.Dir("B"))
	}
}

func TestLoadKeepsFirstChoice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "choices", "x.md")
	r, err := Load(path, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	if r.Order != NewOrder(true) || r.First != "" {
		t.Fatalf("new record = %+v, want order ba and no choice", r)
	}
	// The order is fixed once shown: a later load ignores swap.
	r, err = Load(path, func() bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if r.Order != NewOrder(true) {
		t.Fatalf("reloaded order = %v, want the first one", r.Order)
	}

	first := "## Which?\nB\n## Why?\nit is one loop\n"
	if r, err = Keep(path, r, first); err != nil {
		t.Fatal(err)
	}
	if _, err = Keep(path, r, "## Which?\nA\n## Why?\nchanged my mind\n"); err != nil {
		t.Fatal(err)
	}
	r, err = Load(path, func() bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if r.First != first || r.Choice() != "B" {
		t.Errorf("after a later edit the record is %+v, want the first choice B", r)
	}
	if why := r.Why(); len(why) != 1 || why[0].Answer != "it is one loop" {
		t.Errorf("Why = %+v", why)
	}
}

func TestLoadRejectsBadOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.md")
	if err := os.WriteFile(path, []byte("order: aa\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path, func() bool { return false }); err == nil {
		t.Error("Load accepted order aa")
	}
}

func TestAddReflect(t *testing.T) {
	doc, added := AddReflect("## Which?\nA")
	if !added || doc != "## Which?\nA\n\n## "+Reflect+"\n\n" {
		t.Errorf("AddReflect = %q, %v", doc, added)
	}
	if again, added := AddReflect(doc); added || again != doc {
		t.Errorf("AddReflect added the heading twice: %q", again)
	}
}
