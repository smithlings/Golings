package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/predict"
)

// An exercise with the marker is not done, so list must not run its tests.
func TestListRunsNothingWithTheMarker(t *testing.T) {
	predictRepo(t, solvedY)
	open := marker + "\n\npackage y\n\nconst N = 3\n"
	stage := "//go:build stage%\n\n// Stage %.\n\npackage y\n"
	const closing = "\n\n## " + predict.Submit + "\n\n"
	// It would leave a file behind if it ran.
	const trace = "package y\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestY(t *testing.T) { os.WriteFile(\"ran\", nil, 0o644) }\n"
	write(t, ".", map[string]string{
		"exercises/01_x/02_plain/y.go":               open,
		"exercises/01_x/02_plain/y_test.go":          trace,
		"exercises/01_x/03_predict/y.go":             open,
		"exercises/01_x/03_predict/y_test.go":        trace,
		"exercises/01_x/03_predict/PREDICT.md":       "# P\n\n## How many?" + closing,
		"exercises/01_x/04_stages/y.go":              open,
		"exercises/01_x/04_stages/y_test.go":         trace,
		"exercises/01_x/04_stages/y_stage2_test.go":  strings.ReplaceAll(stage, "%", "2"),
		"exercises/01_x/04_stages/y_stage3_test.go":  strings.ReplaceAll(stage, "%", "3"),
		state + "/stages/01_x/04_stages/stage1/y.go": solvedY,
		"exercises/01_x/05_choose/y.go":              open,
		"exercises/01_x/05_choose/y_test.go":         trace,
		"exercises/01_x/05_choose/CHOOSE.md":         "# C\n\n## A or B?" + closing,
		"solutions/01_x/05_choose/compare/a/y.go":    solvedY,
		"exercises/01_x/06_broken/y.go":              "package y\n\nconst N = 2\n",
		"exercises/01_x/06_broken/y_test.go":         readText("exercises/01_x/01_y/y_test.go"),
		"exercises/01_x/07_triage/TRIAGE.md":         "# T\n\n## 1. One\n\nVerdict:\nWhy:\nSure:\n\n## Next time\n",
		"solutions/01_x/07_triage/KEY.md":            "## 1\nverdict: broken\ncue: c\nBecause.\n",
		"exercises/01_x/08_own/WHERE":                marker + "\n",
		"exercises/01_x/08_own/y_test.go":            trace,
	})
	var err error
	out := printed(t, func() { err = list(t.Context()) })
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"01_y": "done", "02_plain": "todo", "03_predict": "todo (predict first)", "04_stages": "todo (stage 2 of 3)",
		"05_choose": "todo", "06_broken": "todo", "07_triage": "todo (case 1 of 1)", "08_own": "todo",
	} {
		found := false
		for line := range strings.Lines(out) {
			if at, status, _ := strings.Cut(strings.TrimSpace(line), " "); at == "01_x/"+name {
				found = strings.TrimSpace(status) == want
			}
		}
		if !found {
			t.Errorf("%s is not shown as %q in\n%s", name, want, out)
		}
	}
	if !strings.Contains(out, "\n1/8 done\n") {
		t.Errorf("the count is wrong:\n%s", out)
	}
	if ran, _ := filepath.Glob("exercises/*/*/ran"); len(ran) > 0 {
		t.Errorf("list ran the tests of %v", ran)
	}

	// The tests passed once, so the runner keeps an order of the two designs.
	printed(t, func() { judge(filepath.Join("exercises", "01_x", "05_choose")) })
	if out := printed(t, func() { list(t.Context()) }); !strings.Contains(out, "todo (choose)") {
		t.Errorf("after the tests passed:\n%s", out)
	}
}

func TestListSaysHowMany(t *testing.T) {
	predictRepo(t, solvedY)
	before, stderr := moment, os.Stderr
	t.Cleanup(func() { moment, os.Stderr = before, stderr })
	for _, tt := range []struct {
		name string
		code string
		want int
	}{{"one to test", solvedY, 1}, {"none to test", marker + "\n\n" + solvedY, 0}} {
		moment = 0
		write(t, "exercises/01_x/01_y", map[string]string{"y.go": tt.code})
		file, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
		if err != nil {
			t.Fatal(err)
		}
		os.Stderr = file
		printed(t, func() { list(t.Context()) })
		os.Stderr = stderr
		file.Close()
		if got := strings.Count(readText(file.Name()), testingLine(1)); got != tt.want {
			t.Errorf("%s: the line came %d times, want %d", tt.name, got, tt.want)
		}
	}
	if got := testingLine(12); !strings.Contains(got, "the 12 exercises") {
		t.Error(got)
	}
}

// watch and run still say that only the marker is left.
func TestRunSaysThatTheMarkerIsLeft(t *testing.T) {
	predictRepo(t, marker+"\n\n"+solvedY)
	if out := printed(t, func() { runOne(t.Context(), "01_x/01_y") }); !strings.Contains(out, "PASS") || !strings.Contains(out, "line to move on") {
		t.Errorf("run:\n%s", out)
	}
}

func TestClosingLine(t *testing.T) {
	predictRepo(t, solvedY)
	if err := verifyHeaders(""); err != nil {
		t.Fatal(err)
	}
	path := "exercises/01_x/01_y/PREDICT.md"
	write(t, ".", map[string]string{path: strings.Replace(readText(path), "answers are", "answer is", 1)})
	var err error
	if out := printed(t, func() { err = verifyHeaders("") }); err == nil || !strings.Contains(out, path) {
		t.Errorf("verify headers: %v\n%s", err, out)
	}
}

func TestFindStart(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"01_basics/01_hello", "01_basics/02_loops_later", "03_loops/01_for", "03_loops/02_range"} {
		write(t, ".", map[string]string{"exercises/" + dir + "/x_test.go": "package x\n"})
	}
	for part, want := range map[string]string{
		"03_loops": "03_loops/01_for", "03": "03_loops/01_for", "loops": "03_loops/01_for", "exercises/03_loops/": "03_loops/01_for",
		"03_loops/02": "03_loops/02_range", "range": "03_loops/02_range", "hello": "01_basics/01_hello",
		"": "", "0": "", "nothing": "",
	} {
		got, err := findStart(part)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("findStart(%q) = %q, %v, want %q", part, got, err, want)
		}
	}
}
