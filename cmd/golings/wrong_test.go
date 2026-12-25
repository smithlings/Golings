package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestJudgeWrong(t *testing.T) {
	const buildFail = "# x\n./a.go:3:1: undefined: y\nFAIL\tgithub.com/smithlings/golings/_wrong-1/01_x/01_y [build failed]\nFAIL\n"
	const nested = "--- FAIL: TestProject (0.10s)\n    a_test.go:9: go vet: FAIL\texample.org/x [build failed]\nFAIL\n"
	tests := []struct {
		name      string
		r         result
		noCompile bool
		want      string
	}{
		{"accepted", result{passed: true}, false, "PASSES"},
		{"accepted, should not compile", result{passed: true}, true, "PASSES"},
		{"rejected by a test", result{output: "--- FAIL: TestA (0.00s)\n    a_test.go:3: got 1\n"}, false, ""},
		{"does not build", result{output: buildFail}, false, "BUILD"},
		{"does not build, as intended", result{output: buildFail}, true, ""},
		{"builds, should not", result{output: "--- FAIL: TestA (0.00s)\n"}, true, "BUILDS"},
		{"a test's own build fails", result{output: nested}, false, ""},
		{"hangs", result{output: "panic: test timed out after 1m0s", timedOut: true}, false, "TIMEOUT"},
		{"unanswered", result{unanswered: []string{"Q?"}}, false, "PREDICT"},
	}
	for _, tc := range tests {
		if got, _ := judgeWrong(tc.r, tc.noCompile); got != tc.want {
			t.Errorf("%s: judgeWrong = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestFailureReason(t *testing.T) {
	tests := []struct{ output, want string }{
		{"2026/01/01 log line\n--- FAIL: TestA (0.00s)\n    --- FAIL: TestA/b (0.00s)\n        a_test.go:3: got 1, want 2\nFAIL\n", "a_test.go:3: got 1, want 2"},
		{"==================\nWARNING: DATA RACE\nRead at 0x1\n", "WARNING: DATA RACE"},
		{"# pkg\n./a.go:3:1: undefined: y\nFAIL\n", "./a.go:3:1: undefined: y"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := failureReason(tc.output); got != tc.want {
			t.Errorf("failureReason(%q) = %q, want %q", tc.output, got, tc.want)
		}
	}
}

// wrongModule changes to a module with one solved exercise, Double, whose
// external test imports it by path, and the given wrong solutions.
func wrongModule(t *testing.T, wrong map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	files := map[string]string{
		"go.mod":                          "module github.com/smithlings/golings\n\ngo 1.27\n",
		"solutions/01_x/01_y/y.go":        "package y\n\nfunc Double(n int) int { return 2 * n }\n",
		"solutions/01_x/01_y/y_test.go":   "package y_test\n\nimport (\n\t\"testing\"\n\n\t\"github.com/smithlings/golings/solutions/01_x/01_y\"\n)\n\nfunc TestDouble(t *testing.T) {\n\tif got := y.Double(2); got != 4 {\n\t\tt.Errorf(\"Double(2) = %d, want 4\", got)\n\t}\n}\n",
		"solutions/01_x/02_z/z.go":        "package z\n",
		"solutions/01_x/02_z/testdata/ok": "",
	}
	for short, body := range wrong {
		files["solutions/01_x/01_y/testdata/wrong/"+short+"/y.go"] = body
	}
	for name, body := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		write(t, ".", map[string]string{name: body})
	}
}

func noScratch(t *testing.T) {
	t.Helper()
	if left, _ := filepath.Glob(wrongScratchName + "*"); len(left) > 0 {
		t.Errorf("scratch copies left behind: %v", left)
	}
}

func TestVerifyWrong(t *testing.T) {
	tests := []struct {
		name, body, only string
		ok               bool
	}{
		{"rejected", "// Wrong: adds one.\npackage y\n\nfunc Double(n int) int { return n + 1 }\n", "", true},
		{"accepted", "// Wrong: squares.\npackage y\n\nfunc Double(n int) int { return n * n }\n", "01_x/01_y", false},
		{"does not build", "// Wrong: no Double.\npackage y\n", "01_x", false},
		{"must not compile", "// Wrong, must not compile: no Double.\npackage y\n", cleanName("exercises/01_x/"), true},
		{"no note", "package y\n\nfunc Double(n int) int { return n + 1 }\n", "", false},
		{"same as the solution", "package y\n\nfunc Double(n int) int { return 2 * n }\n", "", false},
		{"filter matches nothing", "// Wrong: adds one.\npackage y\n\nfunc Double(n int) int { return n + 1 }\n", "02", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			wrongModule(t, map[string]string{"short": tc.body})
			if err := verifyWrong(t.Context(), tc.only); (err == nil) != tc.ok {
				t.Errorf("verifyWrong = %v, want ok %v", err, tc.ok)
			}
			noScratch(t)
		})
	}
}

// An interrupt while the tests run must remove the copy, and must not wait
// for the test binary, which here never returns.
func TestVerifyWrongInterrupted(t *testing.T) {
	wrongModule(t, map[string]string{"hangs": "// Wrong: never returns.\npackage y\n\nimport \"os\"\n\nfunc Double(n int) int {\n\tos.WriteFile(os.Getenv(\"STARTED\"), nil, 0o644)\n\tselect {}\n}\n"})
	started := filepath.Join(t.TempDir(), "started")
	t.Setenv("STARTED", started)
	t.Setenv("GOLINGS_TIMEOUT", "20s")
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		for ctx.Err() == nil {
			if _, err := os.Stat(started); err == nil {
				cancel()
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	defer cancel()
	err := verifyWrong(ctx, "")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("verifyWrong = %v, want context.Canceled", err)
	}
	noScratch(t)
}

func TestRewriteImports(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"a.go": "import \"m/sol/01\"\nimport \"m/sol/01/sub\"\nimport \"m/sol/012\"\n"})
	if err := rewriteImports(dir, "m/sol/01", "m/tmp"); err != nil {
		t.Fatal(err)
	}
	got := readText(filepath.Join(dir, "a.go"))
	if want := "import \"m/tmp\"\nimport \"m/tmp/sub\"\nimport \"m/sol/012\"\n"; strings.TrimSpace(got) != strings.TrimSpace(want) {
		t.Errorf("rewriteImports:\n%s\nwant\n%s", got, want)
	}
}

func TestNotShown(t *testing.T) {
	dir := t.TempDir()
	text := "// Wrong: a.\r\n// Not on darwin: no events\r\n\r\npackage y\r\n\r\n// Not on windows: too late\r\n"
	below := filepath.Join(dir, "testdata", "program")
	if err := os.MkdirAll(below, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(below, "y.go"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	for goos, want := range map[string]string{"darwin": "no events", "windows": "", "linux": ""} {
		if got := notShown(dir, goos); got != want {
			t.Errorf("notShown on %s = %q, want %q", goos, got, want)
		}
	}
}
