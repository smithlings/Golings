package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCostLine(t *testing.T) {
	one := map[string]string{"a.go": "x\n", "given.go": "g\n"}
	two := map[string]string{"a.go": "x\ny\n", "given.go": "g\n"}
	refA := map[string]string{"a.go": "x\n", "given.go": "g\ng\n"}
	refB := map[string]string{"a.go": "x\nz\nz\n"}
	tests := []struct {
		name                       string
		n                          int
		prev, cur, refPrev, refCur map[string]string
		want                       string
	}{
		{"no start", 1, nil, one, nil, refA, "stage 1: no numbers, because it is the starting point. Each later stage is compared with the one before it."},
		{"a file the reference lacks", 2, one, two, refA, refB, "stage 2: you changed +1 -0 lines in 1 file. The reference changed +2 -0 lines in 1 file."},
		{"no change", 2, one, one, refB, refB, "stage 2: your code passed it without a change. The reference changed nothing."},
		{"no reference", 3, one, two, refB, nil, "stage 3: you changed +1 -0 lines in 1 file. There is no reference to compare with."},
		{"no earlier reference", 3, one, two, nil, refB, "stage 3: you changed +1 -0 lines in 1 file. There is no reference to compare with."},
		{"stage before not saved", 2, nil, two, refB, refB, "stage 2: not counted. Your code from stage 1 was not saved. The reference changed nothing."},
		{"new file", 2, one, two, refB, map[string]string{"a.go": "x\nz\nz\n", "b.go": "n\n"}, "stage 2: you changed +1 -0 lines in 1 file. The reference changed +1 -0 lines in 1 file."},
	}
	for _, tc := range tests {
		if got := costLine(tc.n, tc.prev, tc.cur, tc.refPrev, tc.refCur); got != tc.want {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, tc.want)
		}
	}
}

func TestShownNote(t *testing.T) {
	dir := t.TempDir()
	long := "// Stage 3.\n" + strings.Repeat("// more\n", shortNote)
	write(t, dir, map[string]string{
		"x_stage2_test.go": "//go:build stage2\n\n// Stage 2.\n\npackage x\n",
		"x_stage3_test.go": "//go:build stage3\n\n" + long + "\npackage x\n",
	})
	for _, opened := range []bool{true, false} {
		if got := shownNote(dir, 2, opened); got != "Stage 2." {
			t.Errorf("a short note, opened %v: %q", opened, got)
		}
	}
	if got := shownNote(dir, 3, true); strings.Count(got, "more") != shortNote {
		t.Errorf("a long note when the stage opens: %q", got)
	}
	if got := shownNote(dir, 3, false); strings.Contains(got, "more") || !strings.Contains(got, "x_stage3_test.go") {
		t.Errorf("a long note later: %q", got)
	}
}

func TestStageProblems(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("exercises", "01_a", "01_b")
	ref := func(n int) string { return referenceDir(dir, n) }
	for _, d := range []string{dir, ref(1), ref(2), ref(3)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, dir, map[string]string{
		"a.go": "package x\n", "given.go": "package x\n", "x_test.go": "package x\n",
		"x_stage2_test.go": "//go:build stage2\n\n// Stage 2.\n\npackage x\n",
		"x_stage3_test.go": "//go:build stage3\n\n// Stage 3.\n\npackage x\n",
	})
	for n := 1; n <= 3; n++ {
		write(t, ref(n), map[string]string{"a.go": "package x\n"})
	}
	if got := stageProblems(dir); len(got) != 0 {
		t.Errorf("a given file that no stage copies is fine: %q", got)
	}
	write(t, dir, map[string]string{"x_stage2_test.go": "//go:build stage2\n\npackage x\n"})
	write(t, ref(2), map[string]string{"given.go": "package x\n", "new.go": "package x\n"})
	want := []string{
		"x_stage2_test.go has no opening comment",
		"reference/stage1 lacks given.go",
		"reference/stage3 lacks given.go",
		"reference/stage3 lacks new.go",
	}
	got := stageProblems(dir)
	if !slices.EqualFunc(got, want, strings.HasPrefix) {
		t.Errorf("got %q, want %q", got, want)
	}
	write(t, dir, map[string]string{"x_stage2_test.go": "//go:build stage2\n\n// Stage 2.\n//\n// Reference: a second map.\n\npackage x\n"})
	if got := stageProblems(dir); !strings.Contains(got[0], "stage2/WHY.md") {
		t.Errorf("a line that gives the design away: %q", got)
	}
	if err := os.RemoveAll(ref(3)); err != nil {
		t.Fatal(err)
	}
	if got := stageProblems(dir); !strings.HasPrefix(got[len(got)-1], "reference/stage3 has no code") {
		t.Errorf("a missing reference: %q", got)
	}
}

// Stage 1 has no numbers, and a stage passed by the same code has no change.
func TestRecordStageCost(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("exercises", "01_a", "01_b")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"a.go": "package x\n", "x_stage2_test.go": "//go:build stage2\n\npackage x\n"})
	if line, _, _, err := recordStage(t.Context(), dir, 1); err != nil || !strings.Contains(line, "the starting point") {
		t.Errorf("stage 1: %q, %v", line, err)
	}
	line, ref, _, err := recordStage(t.Context(), dir, 2)
	if err != nil || !strings.Contains(line, "without a change. There is no reference") || len(ref) != 0 {
		t.Errorf("stage 2: %q, %q, %v", line, ref, err)
	}
}

// The learner's commits are in the bundle, so equal Go files say nothing about their work.
func TestRecordStageBundle(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("exercises", "01_a", "01_b")
	for _, d := range []string{dir, referenceDir(dir, 1), referenceDir(dir, 2)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, d, map[string]string{"doc.go": "package x\n", "result.bundle": "commits"})
	}
	write(t, dir, map[string]string{"x_stage2_test.go": "//go:build stage2\n\npackage x\n"})
	for n := 1; n <= 2; n++ {
		if line, ref, _, err := recordStage(t.Context(), dir, n); line != "" || len(ref) != 0 || err != nil {
			t.Errorf("stage %d: %q, %q, %v", n, line, ref, err)
		}
		if _, err := os.Stat(stageDir(dir, n)); err != nil {
			t.Errorf("stage %d has to be saved, or the next one never opens: %v", n, err)
		}
	}
}

// Work on stage 2 that breaks stage 1 must not take the task of stage 2 off the screen.
func TestFailureNoteEarlierStageBroke(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("exercises", "01_a", "01_b")
	passed := func(n int) {
		if err := os.MkdirAll(stageDir(dir, n), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{
		"x_stage2_test.go": "//go:build stage2\n\n// Stage 2: add b.\n\npackage x\n",
		"x_stage3_test.go": "//go:build stage3\n\n// Stage 3.\n" + strings.Repeat("// more\n", shortNote) + "\npackage x\n",
	})
	if got := failureNote(dir, 1, 3, false); got != "" {
		t.Errorf("stage 1 never passed: %q", got)
	}
	passed(1)
	if got := failureNote(dir, 2, 3, true); got != "Stage 2: add b." {
		t.Errorf("stage 2 is the one reached: %q", got)
	}
	want := "Stage 1 passed earlier and fails now. Earlier stages must keep passing.\nYou have reached stage 2, and its task still stands:\n\nStage 2: add b."
	if got := failureNote(dir, 1, 3, false); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	passed(2)
	if got := failureNote(dir, 1, 3, false); !strings.Contains(got, "reached stage 3") || strings.Contains(got, "more") || !strings.Contains(got, "x_stage3_test.go") {
		t.Errorf("a long task is a pointer: %q", got)
	}
	passed(3)
	if got := failureNote(dir, 2, 3, false); !strings.HasPrefix(got, "Stage 2 passed earlier") || !strings.Contains(got, "reached stage 3") {
		t.Errorf("after all stages passed: %q", got)
	}
	// A solution has no progress of its own, only the name it shares with the exercise.
	if got := reachedStage(filepath.Join("solutions", "01_a", "01_b"), 3); got != 1 {
		t.Errorf("a solution reached stage %d", got)
	}
}

// The learner's run builds stage 2 only once stage 1 passes, so a stage 1
// reference need not have what the tests of stage 2 use.
func TestVerifyStages(t *testing.T) {
	const ex, ref = "exercises/01_x/01_y/", "solutions/01_x/01_y/testdata/reference/"
	const one = "package y\n\nfunc Double(n int) int { return 2 * n }\n"
	const both = one + "\nfunc Triple(n int) int { return 3 * n }\n"
	const needsAnswer = "package y\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestAnswer(t *testing.T) {\n\tif _, err := os.ReadFile(\"ANSWER\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n"
	tests := []struct {
		name  string
		files map[string]string
		ok    bool
	}{
		{"each passes its stage", nil, true},
		{"stage 1 fails its test", map[string]string{ref + "stage1/y.go": "package y\n\nfunc Double(n int) int { return n }\n"}, false},
		{"stage 1 does not build", map[string]string{ref + "stage1/y.go": "package y\n"}, false},
		{"stage 2 breaks stage 1", map[string]string{ref + "stage2/y.go": strings.Replace(both, "2 * n", "n", 1)}, false},
		{"stage 2 fails its test", map[string]string{ref + "stage2/y.go": strings.Replace(both, "3 * n", "n", 1)}, false},
		{"stage 2 lacks what its test uses", map[string]string{ref + "stage2/y.go": one}, false},
		{"stage 2 is built with stage 1", map[string]string{ex + "y_stage2_test.go": "// Stage 2.\n\npackage y\n\nvar _ = Triple\n"}, false},
		{"the learner has to add a file", map[string]string{ex + "y_test.go": needsAnswer, "solutions/01_x/01_y/ANSWER": "yes"}, true},
		{"a reference lacks a file that the next one has", map[string]string{ex + "y_test.go": needsAnswer, "solutions/01_x/01_y/ANSWER": "yes", ref + "stage2/ANSWER": "yes"}, false},
		{"predictions are answered", map[string]string{ex + "PREDICT.md": "## Q\n", "solutions/01_x/01_y/PREDICT.md": "## Q\n\nyes\n"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{ref + "stage1/y.go": one, ref + "stage2/y.go": both}
			maps.Copy(files, tc.files)
			soundModule(t, files)
			if err := verifyStages(t.Context(), "01_x/01_y"); (err == nil) != tc.ok {
				t.Errorf("verifyStages = %v, want ok %v", err, tc.ok)
			}
			noScratch(t)
		})
	}
}
