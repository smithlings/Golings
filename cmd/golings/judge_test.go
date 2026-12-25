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

func TestShowVersions(t *testing.T) {
	a := map[string]string{"hall.go": "hall\n", "kit.go": "kit a\n", "store.go": "store\n"}
	b := map[string]string{"extra.go": "extra\n", "hall.go": "hall\n", "kit.go": "kit b\n", "store.go": "store\n"}
	mine := map[string]string{"hall.go": "hall\n", "kit.go": "kit a\n", "store.go": "changed\n"}
	want := "\n=== The same in A and B\n\n--- hall.go (the same as yours in exercises/x)\n\n--- store.go\nstore\n" +
		"\n=== A\n\n--- kit.go\nkit a\n" +
		"\n=== B\n\n--- extra.go (only in B)\nextra\n\n--- kit.go\nkit b\n"
	if got := showVersions(a, b, mine, "exercises/x"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if got := showVersions(b, a, mine, "exercises/x"); !strings.Contains(got, "--- extra.go (only in A)\n") {
		t.Errorf("a file that only A has:\n%s", got)
	}
	one, two := map[string]string{"a.go": "1\n"}, map[string]string{"a.go": "2\n"}
	if got := showVersions(one, two, one, "exercises/x"); got != "\n=== A\n\n--- a.go\n1\n\n=== B\n\n--- a.go\n2\n" {
		t.Errorf("nothing shared:\n%s", got)
	}
}

// A key that the parsers skip in part has to fail the check, with its line.
func TestVerifyJudgementReadsTheWholeKey(t *testing.T) {
	const key = "solutions/01_x/01_y/KEY.md"
	soundModule(t, map[string]string{
		"exercises/01_x/01_y/REVIEW.md": "# R\n",
		key:                             "# Key\n\n## {a.go|x}\nkind: extra\ncue: c\n\n## a.go:1\nkind: problem\nalso: 24}, {a.go:2}\ncue: c\n",
	})
	v := &judgeCheck{ctx: t.Context(), used: map[string][]string{}, name: "01_x/01_y"}
	v.exercise(filepath.FromSlash("exercises/01_x/01_y"), "REVIEW.md")
	for _, want := range []string{`KEY.md:3: the heading "{a.go|x}"`, `KEY.md:9: also has "24}"`, `KEY.md:9: also has "{a.go:2}"`} {
		if !strings.Contains(strings.Join(v.problems, "\n"), want) {
			t.Errorf("no %s in %q", want, v.problems)
		}
	}
}
