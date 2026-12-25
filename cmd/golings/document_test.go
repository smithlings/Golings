package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const firstDoc = "# T\n\n## Move 1\n\nExpect: x\nCheck: a\n\n## Move 2\n\nExpect: y\nCheck: %2\n\n## Cause\n\nCause: %c\n\n## Next time\n"

const firstKey = "## a\ncost: 1 minute\nA.\n\n## b\ncost: 1 hour\nB.\n\n## cause 1\nverdict: wrong\nNo.\n\n## cause 2\nverdict: right\nYes.\n\n## order\nmoves: a\ncue: c\nWhy.\n"

// inTempRepo makes one exercise in a new directory and works there.
func inTempRepo(t *testing.T, kind, key string) (dir string, write func(string)) {
	t.Helper()
	t.Chdir(t.TempDir())
	dir = filepath.Join("exercises", "01_a", "01_b")
	sol := filepath.Join("solutions", "01_a", "01_b")
	for _, d := range []string{dir, sol} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	put := func(path, text string) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(sol, "KEY.md"), key)
	return dir, func(doc string) { put(filepath.Join(dir, kind), doc) }
}

func TestPeekLocksNothing(t *testing.T) {
	dir, write := inTempRepo(t, "TRIAGE.md", "## 1\nverdict: broken\ncue: c\nBecause.\n")
	write("# T\n\n## 1. One\n\nVerdict: fine\nWhy: w\nSure: 80%\n\n## Next time\n")
	if d := checkDoc(dir, "TRIAGE.md", time.Now(), true); d.done || d.status != "case 1 of 1" {
		t.Errorf("peek: %+v", d)
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatalf("peek wrote to %s", state)
	}
	if d := checkDoc(dir, "TRIAGE.md", time.Now(), false); d.done || !d.missed || !strings.Contains(d.text, "Because.") {
		t.Errorf("run: %+v", d)
	}
}

func TestTriageMissingHeading(t *testing.T) {
	dir, write := inTempRepo(t, "TRIAGE.md", "## 1\nverdict: broken\ncue: c\nOne.\n\n## 2\nverdict: fine\ncue: d\nTwo.\n")
	one := "## 1. One\n\nVerdict: fine\nWhy: w\nSure: 80%\n\n"
	two := "## 2. Two\n\nVerdict: fine\nWhy: w\nSure: 80%\n\n"
	for missing, doc := range map[string]string{"case 1": two, "case 2": one} {
		write("# T\n\n" + doc + "## Next time\n")
		if d := checkDoc(dir, "TRIAGE.md", time.Now(), false); d.done || !strings.Contains(d.status, missing) {
			t.Errorf("without %s: %+v", missing, d)
		}
	}
	write("# T\n\n" + one + two + "## Next time\n")
	checkDoc(dir, "TRIAGE.md", time.Now(), false)
	if d := checkDoc(dir, "TRIAGE.md", time.Now(), false); !strings.Contains(d.text, "One.") || strings.Contains(d.text, "Two.") {
		t.Errorf("a rerun should explain only the miss: %+v", d)
	}
}

func TestTriageBrokenForDepends(t *testing.T) {
	key := ""
	doc := "# T\n"
	for n, k := range []string{"depends", "depends", "fine", "depends"} {
		key += fmt.Sprintf("## %d\nverdict: %s\ncue: c\nText %d.\n\n", n+1, k, n+1)
	}
	for n, v := range []string{"broken", "fine", "broken", "broken"} {
		doc += fmt.Sprintf("\n## %d. T\n\nVerdict: %s\nWhy: w\nSure: 90%%\n", n+1, v)
	}
	dir, write := inTempRepo(t, "TRIAGE.md", key)
	write(doc + "\n## Next time\n")
	text := checkDoc(dir, "TRIAGE.md", time.Now(), false).text
	if n := strings.Count(text, "Which sentence above the code"); n != 2 {
		t.Errorf("the question came %d times, want it for cases 1 and 4 only:\n%s", n, text)
	}
	if want := "You said broken where the answer is depends: 2 of 3."; !strings.Contains(text, want) {
		t.Errorf("no %q in:\n%s", want, text)
	}
}

func TestFirstMove(t *testing.T) {
	dir, write := inTempRepo(t, "FIRST.md", firstKey)
	doc := func(second, cause string) string {
		return strings.NewReplacer("%2", second, "%c", cause).Replace(firstDoc)
	}
	write(doc("a", "1"))
	d := checkDoc(dir, "FIRST.md", time.Now(), false)
	if d.done || !strings.Contains(d.text, "does not count yet") || strings.Contains(d.text, "is not the one") {
		t.Errorf("a cause before the first result: %+v", d)
	}
	d = checkDoc(dir, "FIRST.md", time.Now(), false)
	if d.done || !strings.Contains(d.text, "already ran check a") || !strings.Contains(d.text, "is not the one") {
		t.Errorf("a repeated check and a wrong cause: %+v", d)
	}
	write(doc("", "2"))
	if d = checkDoc(dir, "FIRST.md", time.Now(), false); d.done || !strings.Contains(d.text, "c: Next time") {
		t.Errorf("the first cause was wrong, so a line is still needed: %+v", d)
	}
	write(doc("", "2") + "c: Next time I see x, I check y\n")
	if d = checkDoc(dir, "FIRST.md", time.Now(), false); !d.done {
		t.Errorf("not done: %+v", d)
	}
}

func TestFindExercise(t *testing.T) {
	_, write := inTempRepo(t, "TRIAGE.md", "")
	write("# T\n")
	for part, want := range map[string]string{"01_a/01_b": "01_a/01_b", "01_b": "01_a/01_b", "exercises/01_a/01_b/": "01_a/01_b", "zzz": "", "": ""} {
		got, err := findExercise(part)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("findExercise(%q) = %q, %v", part, got, err)
		}
	}
}

func TestOutOfOrder(t *testing.T) {
	dir, write := inTempRepo(t, "FIRST.md", firstKey)
	write("# T\n\n## Move 1\n\nExpect:\nCheck:\n\n## Cause\n\nCause: 2\n")
	if d := checkDoc(dir, "FIRST.md", time.Now(), false); !strings.Contains(d.text, "only after you have seen") {
		t.Errorf("a cause before any move: %+v", d)
	}
	write("# T\n\n## Move 1\n\nExpect: x\nCheck: a\n\n## Cause\n\nCause: lock\n")
	if d := checkDoc(dir, "FIRST.md", time.Now(), false); !strings.Contains(d.text, "not the number of a cause") {
		t.Errorf("a cause that is a word: %+v", d)
	}
}

func TestFirstSolutionInOneRun(t *testing.T) {
	inTempRepo(t, "FIRST.md", firstKey)
	dir := filepath.Join("solutions", "01_a", "01_b")
	doc := "# T\n\n## Move 1\n\nExpect: x\nCheck: a\n\n## Cause\n\nCause: 2\n"
	if err := os.WriteFile(filepath.Join(dir, "FIRST.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	if d := checkDoc(dir, "FIRST.md", time.Now(), false); !d.done || d.missed {
		t.Errorf("a solution: %+v", d)
	}
}

func TestFinishedStaysFinished(t *testing.T) {
	dir, write := inTempRepo(t, "FIRST.md", firstKey)
	run := func(doc string) docResult {
		write(doc)
		return checkDoc(dir, "FIRST.md", time.Now(), false)
	}
	doc := func(second, cause string) string {
		return strings.NewReplacer("%2", second, "%c", cause).Replace(firstDoc)
	}
	run(doc("", ""))
	run(doc("", "1"))
	if d := run(doc("", "2") + "c: Next time I see x, I check y\n"); !d.done || !strings.Contains(d.text, "first answer was cause 1") {
		t.Errorf("solved: %+v", d)
	}
	if d := run(doc("b", "")); !d.done || !strings.Contains(d.text, "You used 1 move.") {
		t.Errorf("a cleared cause, a new move and no line: %+v", d)
	}
	if d := checkDoc(dir, "FIRST.md", time.Now(), true); !d.done {
		t.Errorf("list says it is open: %+v", d)
	}
}

func TestMissingMoveHeading(t *testing.T) {
	dir, write := inTempRepo(t, "FIRST.md", firstKey)
	write("# T\n\n## Move 2\n\nExpect: y\nCheck: b\n\n## Cause\n\nCause:\n")
	if d := checkDoc(dir, "FIRST.md", time.Now(), false); !strings.Contains(d.text, `"## Move 1"`) || strings.Contains(d.text, "B.") {
		t.Errorf("without Move 1: %+v", d)
	}
	write("# T\n\n## Move 1\n\nExpect: x\nCheck: a\n\n## Cause\n\nCause:\n")
	if d := checkDoc(dir, "FIRST.md", time.Now(), false); !strings.Contains(d.text, `"## Move 2"`) {
		t.Errorf("without Move 2: %+v", d)
	}
}

func TestReviewEdges(t *testing.T) {
	dir, write := inTempRepo(t, "REVIEW.md", "## a.go:1\nkind: problem\ncue: c\nBad.\n")
	if err := os.WriteFile(filepath.Join(dir, "change.diff"), []byte("=== a.go\n   1 +x\n\n=== gone.go\n     -y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := func(more string) string {
		return "# T\n\n## Your comments\n\na.go:1 bad\ngone.go:1 why delete it\n" + more + "\n## Next time\n\n## Ready? Write yes below once your answers are final.\n\nyes\n"
	}
	write(doc(""))
	if d := checkDoc(dir, "REVIEW.md", time.Now(), false); !d.done || strings.Contains(d.text, "You changed") {
		t.Errorf("a comment on a deleted file: %+v", d)
	}
	write(doc("one more thing\n"))
	if d := checkDoc(dir, "REVIEW.md", time.Now(), false); !d.done || !strings.Contains(d.text, "You changed") {
		t.Errorf("a malformed line added later: %+v", d)
	}
}

func TestReviewSharedLine(t *testing.T) {
	dir, write := inTempRepo(t, "REVIEW.md", "## a.go:1\nkind: problem\nalso: 3\ncue: x\nFirst.\n\n## a.go:2\nkind: problem\nalso: 3\ncue: y\nSecond.\n")
	if err := os.WriteFile(filepath.Join(dir, "change.diff"), []byte("=== a.go\n   1 +x\n   2 +y\n   3 +z\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	write("# T\n\n## Your comments\n\na.go:1 one\na.go:3 both\n\n## Next time\n\n## Ready? Write yes below once your answers are final.\n\nyes\n")
	d := checkDoc(dir, "REVIEW.md", time.Now(), false)
	if !d.done || d.missed {
		t.Errorf("a shared line is a find: %+v", d)
	}
	for text, want := range map[string]int{
		"a problem you found": 2,
		"    you wrote: a.go:3 both\n    this line belongs to two problems; check that your comment names both\n": 2,
		"First.": 1, "Second.": 1, "You found 2 of 2 problems, with": 1, "to check": 0,
	} {
		if got := strings.Count(d.text, text); got != want {
			t.Errorf("%q is there %d times, want %d:\n%s", text, got, want, d.text)
		}
	}
	cues := loadCues()
	if _, asked := cues["y"]; asked || len(cues) != 1 {
		t.Errorf("only the cue with a line of its own is settled: %+v", cues)
	}
}

func TestReviewScoreCountsACommentOnce(t *testing.T) {
	for comments, want := range map[string]string{
		"a.go:3 one\n":                       "You found 1 of 3 problems, 1 to check, with 0 false alarms.",
		"a.go:3 one\na.go:4 z\n":             "You found 2 of 3 problems, 1 to check, with 0 false alarms.",
		"a.go:3 one\na.go:3 two\na.go:4 z\n": "You found 3 of 3 problems, with 0 false alarms.",
		"a.go:1 one\na.go:3 two\na.go:4 z\n": "You found 3 of 3 problems, with 0 false alarms.",
		"a.go:3 one\na.go:4 z\na.go:5 odd\n": "You found 2 of 3 problems, 1 to check, with 1 false alarm.",
	} {
		dir, write := inTempRepo(t, "REVIEW.md", "## a.go:1\nkind: problem\nalso: 3\ncue: x\nFirst.\n\n## a.go:3\nkind: problem\ncue: y\nSecond.\n\n## a.go:4\nkind: problem\ncue: z\nThird.\n\n## a.go:5\nkind: fine\ncue: w\nFine.\n")
		if err := os.WriteFile(filepath.Join(dir, "change.diff"), []byte("=== a.go\n   1 +x\n   2 +y\n   3 +z\n   4 +z\n   5 +z\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		write("# T\n\n## Your comments\n\n" + comments + "\n## Next time\n\n## Ready? Write yes below once your answers are final.\n\nyes\n")
		d := checkDoc(dir, "REVIEW.md", time.Now(), false)
		if !strings.Contains(d.text, want) {
			t.Errorf("%q: want %q in\n%s", comments, want, d.text)
		}
		check := strings.Contains(want, "to check")
		for _, text := range []string{"a.go:1: a problem to check yourself", "If yours\nnames more of them"} {
			if strings.Contains(d.text, text) != check {
				t.Errorf("%q: %q is there: %v\n%s", comments, text, !check, d.text)
			}
		}
		if strings.Contains(comments, "a.go:4") && (strings.Contains(d.text, "not mention") || d.missed != strings.Contains(comments, "odd")) {
			t.Errorf("%q: a problem to check is not a miss: %+v", comments, d)
		}
	}
}

func TestReviewCauseInAnotherFile(t *testing.T) {
	dir, write := inTempRepo(t, "REVIEW.md", "## a_test.go:2\nkind: problem\nalso: 3, a.go:1-2\ncue: x\nFirst.\n\n## a.go:4\nkind: fine\ncue: y\nFine.\n")
	if err := os.WriteFile(filepath.Join(dir, "change.diff"), []byte("=== a.go\n   1 +a\n   2 +b\n   3 +c\n   4 +d\n\n=== a_test.go\n   1 +x\n   2 +y\n   3 +z\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	write("# T\n\n## Your comments\n\na.go:2 the cause\na.go:4 odd\n\n## Next time\n\n## Ready? Write yes below once your answers are final.\n\nyes\n")
	d := checkDoc(dir, "REVIEW.md", time.Now(), false)
	for _, want := range []string{
		"a_test.go:2-3: a problem you found\n    you wrote: a.go:2 the cause\n",
		"You found 1 of 1 problems, with 1 false alarm.",
		"write a line for each of these cues",
		"  y: Next time I see",
	} {
		if !strings.Contains(d.text, want) {
			t.Errorf("no %q in:\n%s", want, d.text)
		}
	}
	// Every problem was found, so nothing was missed: the cue is that of a false alarm.
	for _, not := range []string{"you missed", "did not mention", "  x: Next time"} {
		if strings.Contains(d.text, not) {
			t.Errorf("%q in:\n%s", not, d.text)
		}
	}
}

func TestWriteStateReplacesInOneStep(t *testing.T) {
	t.Chdir(t.TempDir())
	path := filepath.Join(state, "cues.json")
	if err := writeState(path, []byte("old")); err != nil {
		t.Fatal(err)
	}
	// A second name of the old file still shows its text, unless it was written over.
	if err := os.Link(path, "reader"); err != nil {
		t.Skip(err)
	}
	if err := writeState(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if got := readText("reader"); got != "old" {
		t.Errorf("a reader of the old file sees %q", got)
	}
	if got := readText(path); got != "new" {
		t.Errorf("%s = %q, want new", path, got)
	}
	if entries, err := os.ReadDir(state); err != nil || len(entries) != 1 {
		t.Errorf("%d files in %s, want 1 (%v)", len(entries), state, err)
	}
}
