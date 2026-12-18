package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/choose"
)

func TestRelabel(t *testing.T) {
	text := "{a} has a seam. {b} does not, so {a} wins.\nA plain A or B stays."
	cases := []struct {
		swap bool
		want string
	}{
		{false, "A has a seam. B does not, so A wins.\nA plain A or B stays."},
		{true, "B has a seam. A does not, so B wins.\nA plain A or B stays."},
	}
	for _, c := range cases {
		if got := relabel(text, choose.NewOrder(c.swap)); got != c.want {
			t.Errorf("relabel(swap %v) = %q, want %q", c.swap, got, c.want)
		}
	}
}

func TestJudgeFlow(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("exercises", "01_x", "01_y")
	for _, d := range []string{dir, filepath.Join(compareDir(dir), "a")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if !hasCompare(dir) {
		t.Fatal("hasCompare = false")
	}
	doc := filepath.Join(dir, "CHOOSE.md")
	write(t, dir, map[string]string{"CHOOSE.md": "intro\n## Which, A or B?\n\n## Why?\n\n"})

	j := judge(dir)
	if j.err != nil || j.revealed() || j.reflected || len(j.status.Open) != 2 {
		t.Fatalf("shipped: %+v", j)
	}
	order := j.order

	write(t, dir, map[string]string{"CHOOSE.md": "## Which, A or B?\nmaybe\n## Why?\nhm\n"})
	if j = judge(dir); j.revealed() || !j.status.BadPick {
		t.Fatalf("bad pick: %+v", j)
	}

	first := "## Which, A or B?\nB\n## Why?\nshorter\n"
	write(t, dir, map[string]string{"CHOOSE.md": first})
	j = judge(dir)
	if !j.revealed() || j.reflected || j.record.Choice() != "B" || j.order != order {
		t.Fatalf("chosen: %+v", j)
	}
	data, _ := os.ReadFile(doc)
	if !strings.Contains(string(data), "## "+choose.Reflect) {
		t.Fatalf("CHOOSE.md did not get the last question:\n%s", data)
	}

	// A later edit does not change the kept choice.
	write(t, dir, map[string]string{"CHOOSE.md": "## Which, A or B?\nA\n## Why?\nchanged\n## " + choose.Reflect + "\nB, mostly\n"})
	j = judge(dir)
	if j.record.First != first || !j.reflected {
		t.Fatalf("reflected: %+v", j)
	}
	r := result{dir: dir, passed: true, judge: j}
	if !r.done() {
		t.Error("done() = false after the last answer")
	}
	r.judge.reflected = false
	if r.done() {
		t.Error("done() = true before the last answer")
	}
}
