package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/smithlings/golings/internal/linediff"
	"github.com/smithlings/golings/internal/predict"
)

func TestStageOf(t *testing.T) {
	tests := []struct {
		file string
		want int
		ok   bool
	}{
		{"truncate_stage2_test.go", 2, true},
		{"truncate_stage12_test.go", 12, true},
		{"a_b_stage3_test.go", 3, true},
		{"truncate_test.go", 0, false},
		{"truncate_stage1_test.go", 1, false}, // stage 1 is the plain test file
		{"truncate_stage0_test.go", 0, false},
		{"truncate_stagex_test.go", 0, false},
		{"truncate_stage2.go", 0, false},
		{"stage2_test.go", 0, false},
	}
	for _, tc := range tests {
		got, ok := stageOf(tc.file)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("stageOf(%q) = %d, %v, want %d, %v", tc.file, got, ok, tc.want, tc.ok)
		}
	}
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStageCountAndNote(t *testing.T) {
	dir := t.TempDir()
	if got := stageCount(dir); got != 1 {
		t.Errorf("stageCount(empty) = %d, want 1", got)
	}
	write(t, dir, map[string]string{
		"x.go":             "package x\n",
		"x_test.go":        "package x\n",
		"x_stage2_test.go": "//go:build stage2\n\n// Stage 2 of 3.\n// Add multi-byte input.\n\npackage x\n// not part of the note\n",
		"x_stage3_test.go": "//go:build stage3\n\npackage x\n",
	})
	if got := stageCount(dir); got != 3 {
		t.Errorf("stageCount = %d, want 3", got)
	}
	tests := []struct {
		n    int
		want string
	}{
		{1, ""},
		{2, "Stage 2 of 3.\nAdd multi-byte input."},
		{3, ""},
		{4, ""},
	}
	for _, tc := range tests {
		if got := stageNote(dir, tc.n); got != tc.want {
			t.Errorf("stageNote(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

func TestReferenceNote(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join("exercises", "01_x", "01_y")
	write(t, ".", map[string]string{"solutions/01_x/01_y/testdata/reference/stage2/WHY.md": "cheap because of runes.\n"})
	if got := referenceNote(dir, 2); got != "cheap because of runes." {
		t.Errorf("referenceNote = %q", got)
	}
	if got := referenceNote(dir, 3); got != "" {
		t.Errorf("referenceNote(3) = %q, want empty", got)
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		s    linediff.Stats
		want string
	}{
		{linediff.Stats{}, "nothing"},
		{linediff.Stats{Added: 3, Removed: 1, Files: 1}, "+3 -1 lines in 1 file"},
		{linediff.Stats{Added: 0, Removed: 4, Files: 2}, "+0 -4 lines in 2 files"},
	}
	for _, tc := range tests {
		if got := describe(tc.s); got != tc.want {
			t.Errorf("describe(%+v) = %q, want %q", tc.s, got, tc.want)
		}
	}
}

func TestLearning(t *testing.T) {
	for dir, want := range map[string]bool{
		"exercises/25_instinct/02_staged_truncate": true,
		"solutions/25_instinct/02_staged_truncate": false,
		"exercises": false,
	} {
		if got := learning(dir); got != want {
			t.Errorf("learning(%q) = %v, want %v", dir, got, want)
		}
	}
}

func TestRecallNote(t *testing.T) {
	t.Chdir(t.TempDir())
	ex := filepath.Join("exercises", "09_x", "08_recall_y")
	if got := recallNote(ex); got != "" {
		t.Errorf("recallNote without RECALL.md = %q, want empty", got)
	}
	sol := filepath.Join("solutions", "09_x", "08_recall_y")
	if err := os.MkdirAll(sol, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sol, "RECALL.md"), []byte("07_maps/02_nil_map\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := recallNote(ex); got != "07_maps/02_nil_map" {
		t.Errorf("recallNote = %q, want %q", got, "07_maps/02_nil_map")
	}
}

func TestHint(t *testing.T) {
	t.Chdir(t.TempDir())
	ex := "01_x/01_y"
	if err := os.MkdirAll(filepath.Join("exercises", ex), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := hint(ex); err == nil {
		t.Error("hint without HINTS.md: want an error")
	}
	sol := filepath.Join("solutions", ex)
	if err := os.MkdirAll(sol, 0o755); err != nil {
		t.Fatal(err)
	}
	doc := "intro\n## Look at Add\none\n## The map is nil\ntwo\n"
	if err := os.WriteFile(filepath.Join(sol, "HINTS.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := hintLine(ex); !strings.Contains(got, "0 of 2") {
		t.Errorf("hintLine before any hint = %q", got)
	}
	for want := 1; want <= 3; want++ {
		if err := hint(ex); err != nil {
			t.Fatal(err)
		}
		if got := hintsShown(ex); got != min(want, 2) {
			t.Errorf("after %d calls hintsShown = %d, want %d", want, got, min(want, 2))
		}
	}
	if got := hintLine(ex); got != "" {
		t.Errorf("hintLine after every hint = %q, want empty", got)
	}
}

// A save made while the check runs must not be lost: the baseline is taken
// before the check, so waitForChange sees the difference and returns at once.
func TestWaitForChangeSeesSaveDuringCheck(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	if err := os.WriteFile(file, []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := snapshot(dir)
	// The save that lands while the tests run.
	if err := os.WriteFile(file, []byte("package a // edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if err := waitForChange(ctx, dir, before, func() bool { return false }); err != nil {
		t.Fatalf("waitForChange missed a save made during the check: %v", err)
	}
}

// A snapshot that fails partway leaves nothing behind for a later run to
// mistake for a finished one.
func TestWriteSnapshotLeavesNoPartial(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	cur := filepath.Join(parent, "stage1")
	// A file where the temporary directory should go makes the copy fail.
	if err := os.WriteFile(cur+".partial", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(parent, 0o755) })
	// Windows ignores directory permission bits, and root ignores them too.
	probe := filepath.Join(parent, "probe")
	if f, err := os.Create(probe); err == nil {
		f.Close()
		os.Remove(probe)
		t.Skip("directory permissions are not enforced here")
	}
	if err := writeSnapshot(t.Context(), src, cur, 1); err == nil {
		t.Fatal("writeSnapshot succeeded in a read-only directory")
	}
	if _, err := os.Stat(cur); err == nil {
		t.Fatalf("%s exists after a failed snapshot", cur)
	}

	os.Chmod(parent, 0o755)
	if err := writeSnapshot(t.Context(), src, cur, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cur, "a.go")); err != nil {
		t.Fatalf("snapshot incomplete: %v", err)
	}
	if _, err := os.Stat(cur + ".partial"); err == nil {
		t.Fatal("temporary directory left behind")
	}
}

func TestExercisesIn(t *testing.T) {
	_, write := inTempRepo(t, "TRIAGE.md", "")
	write("# T\n")
	all, err := exercises("exercises")
	if err != nil || len(all) != 1 {
		t.Fatalf("exercises = %v, %v", all, err)
	}
	if got, err := exercisesIn("exercises", name(all[0])); err != nil || len(got) != 1 {
		t.Errorf("by name: %v, %v", got, err)
	}
	if got, err := exercisesIn("exercises", "typo"); err == nil {
		t.Errorf("a name that matches nothing must be an error, got %v", got)
	}
}

func TestPredictionReport(t *testing.T) {
	dir, _ := inTempRepo(t, "PREDICT.md", "")
	key := "# T\n\n## How many?\n\nThree.\n\n## " + predict.Submit + "\n\nyes\n"
	if err := os.WriteFile(filepath.Join("solutions", name(dir), "PREDICT.md"), []byte(key), 0o644); err != nil {
		t.Fatal(err)
	}
	mine := strings.Replace(key, "Three.", "Two.", 1)
	if got := predictionReport(dir, mine, false); !strings.Contains(got, "Two.") || strings.Contains(got, "Three.") || strings.Contains(got, "yes") {
		t.Errorf("before the tests pass:\n%s", got)
	}
	if got := predictionReport(dir, mine, true); !strings.Contains(got, "Two.") || !strings.Contains(got, "Three.") {
		t.Errorf("after they pass:\n%s", got)
	}
}
