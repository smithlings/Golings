package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const noCode = "exercises/01_x/01_y/"

func TestProgramDir(t *testing.T) {
	soundModule(t, map[string]string{
		noCode + "BRIEF.md":         "# Y\n",
		noCode + "WHERE":            "// I AM NOT DONE\n",
		noCode + "program/go.mod":   "module p\n",
		noCode + "empty/x":          "",
		"exercises/01_x/02_z/WHERE": "../01_y/program\n",
	})
	dir := filepath.FromSlash("exercises/01_x/01_y")
	outside := t.TempDir()
	write(t, outside, map[string]string{"go.mod": "module q\n"})
	tests := []struct {
		name, where string
		ok          bool
	}{
		{"as shipped", "// I AM NOT DONE\n// a note\n", false},
		{"below the exercise", "program\n", true},
		{"below the marker, from Windows", "// I AM NOT DONE\r\n\r\nprogram\r\n", true},
		{"outside the repo", outside + "\n", true},
		{"no module", "empty\n", false},
		{"no folder", "nowhere\n", false},
	}
	for _, tc := range tests {
		write(t, dir, map[string]string{"WHERE": tc.where})
		if got := programDir(dir); (got != "") != tc.ok {
			t.Errorf("%s: programDir = %q, want a folder: %v", tc.name, got, tc.ok)
		}
	}
	if got := programDir(filepath.FromSlash("exercises/01_x/02_z")); got != "" {
		t.Errorf("an exercise without a brief has the program folder %q", got)
	}
}

func TestSnapshotSeesTheProgram(t *testing.T) {
	outside := t.TempDir()
	if err := os.Mkdir(filepath.Join(outside, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, outside, map[string]string{"go.mod": "module q\n", "main.go": "package main\n"})
	soundModule(t, map[string]string{noCode + "BRIEF.md": "# Y\n", noCode + "WHERE": outside + "\n"})
	before := snapshot(noCode)
	write(t, filepath.Join(outside, ".git"), map[string]string{"index": "x"})
	if snapshot(noCode) != before {
		t.Error("a change that git made to its own files counts as an edit")
	}
	write(t, outside, map[string]string{"main.go": "package main\n\nfunc main() {}\n"})
	if snapshot(noCode) == before {
		t.Error("an edit of the learner's program was not seen")
	}
}

func TestSnapshotSeesANewModule(t *testing.T) {
	outside := t.TempDir()
	soundModule(t, map[string]string{noCode + "BRIEF.md": "# Y\n", noCode + "WHERE": outside + "\n"})
	before := snapshot(noCode)
	write(t, outside, map[string]string{"go.mod": "module q\n"})
	if snapshot(noCode) == before {
		t.Error("go mod init in the folder that WHERE names was not seen")
	}
}

func TestNestedTestsAreNoExercise(t *testing.T) {
	soundModule(t, map[string]string{
		noCode + "program/sum/sum_test.go": "package sum\n",
		"exercises/01_x/01_yes/a_test.go":  "package a\n",
	})
	got, err := exercises("exercises")
	for i := range got {
		got[i] = filepath.ToSlash(got[i])
	}
	if want := []string{"exercises/01_x/01_y", "exercises/01_x/01_yes", "exercises/01_x/02_z"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("exercises = %v, %v, want %v", got, err, want)
	}
}

func TestBrief(t *testing.T) {
	const good = "# Y\n\nDone when: it prints 6.\n"
	for _, tc := range []struct {
		name, brief, solved string
		done, headers       bool
	}{
		{"good", good, good, true, true},
		{"nothing says when it is done", "# Y\n", "# Y\n", false, true},
		{"the copy is older", good, good + "Or 7.\n", true, false},
	} {
		soundModule(t, map[string]string{noCode + "BRIEF.md": tc.brief, "solutions/01_x/01_y/BRIEF.md": tc.solved})
		if err := verifyDone("01_x/01_y"); (err == nil) != tc.done {
			t.Errorf("%s: verifyDone = %v, want ok %v", tc.name, err, tc.done)
		}
		if err := verifyHeaders("01_x/01_y"); (err == nil) != tc.headers {
			t.Errorf("%s: verifyHeaders = %v, want ok %v", tc.name, err, tc.headers)
		}
	}
}

// A passed result from the cache would hide that the program broke since.
func TestNoCodeIsNeverCached(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, map[string]string{"go.mod": "module q\n", "answer": "6"})
	soundModule(t, map[string]string{
		noCode + "BRIEF.md":  "# Y\n",
		noCode + "WHERE":     outside + "\n",
		noCode + "y_test.go": "package y_test\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestAnswer(t *testing.T) {\n\twhere, _ := os.ReadFile(\"WHERE\")\n\tgot, _ := os.ReadFile(filepath.Join(strings.TrimSpace(string(where)), \"answer\"))\n\tif string(got) != \"6\" {\n\t\tt.Errorf(\"answer = %q, want 6\", got)\n\t}\n}\n",
	})
	if r := check(t.Context(), noCode, true); !r.passed {
		t.Fatalf("the first run failed:\n%s", r.output)
	}
	write(t, outside, map[string]string{"answer": "7"})
	if r := check(t.Context(), noCode, true); r.passed {
		t.Error("the program is broken now, and the run still passes")
	}
}

// The test never calls main, so the linker drops it and the test binary stays the
// same when only main changes.
func TestStartedProgramIsNeverCached(t *testing.T) {
	program := func(answer string) string {
		return "package main\n\nimport \"os\"\n\nfunc main() { run(\"6\", \"7\") }\n\nfunc run(a, b string) { os.Stdout.WriteString(" + answer + ") }\n"
	}
	soundModule(t, nil)
	if err := os.RemoveAll(noCode); err != nil {
		t.Fatal(err)
	}
	write(t, ".", map[string]string{
		noCode + "main.go":      program("a"),
		noCode + "main_test.go": "package main\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestAnswer(t *testing.T) {\n\tif got, err := exec.Command(\"go\", \"run\", \".\").Output(); string(got) != \"6\" {\n\t\tt.Errorf(\"printed %q, %v, want 6\", got, err)\n\t}\n}\n",
	})
	if r := check(t.Context(), noCode, true); !r.passed {
		t.Fatalf("the first run failed:\n%s", r.output)
	}
	write(t, ".", map[string]string{noCode + "main.go": program("b")})
	if r := check(t.Context(), noCode, true); r.passed {
		t.Error("the program is broken now, and the run still passes")
	}
}

func TestSkippedStages(t *testing.T) {
	soundModule(t, map[string]string{
		noCode + "y_stage2_test.go": "//go:build stage2\n\n// Stage 2. Stop.\n//\n// Skipped on windows: no such signal.\n// Read it.\n\npackage y\n",
	})
	if got := skippedStages(noCode, "linux"); len(got) != 0 {
		t.Errorf("linux: %q", got)
	}
	got := strings.Join(skippedStages(noCode, "windows"), "|")
	if want := "Stage 2 was skipped, so nothing has tested it. no such signal.\nRead it."; got != want {
		t.Errorf("windows: %q, want %q", got, want)
	}
}

// A wrong solution that only a skipped stage can catch is no problem there.
func TestVerifyWrongOnASkippedStage(t *testing.T) {
	wrongModule(t, map[string]string{"short": "// Wrong: squares.\npackage y\n\nfunc Double(n int) int { return n * n }\n"})
	for goos, ok := range map[string]bool{runtime.GOOS: true, "elsewhere": false} {
		write(t, ".", map[string]string{"solutions/01_x/01_y/y_stage2_test.go": "//go:build stage2\n\n// Stage 2.\n//\n// Skipped on " + goos + ": why.\n\npackage y_test\n"})
		if err := verifyWrong(t.Context(), ""); (err == nil) != ok {
			t.Errorf("skipped on %s: verifyWrong = %v, want ok %v", goos, err, ok)
		}
	}
}
