package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDrill(t *testing.T) {
	inTempRepo(t, "TRIAGE.md", "")
	bank := filepath.Join("drills", "01_a")
	code := filepath.Join("exercises", "01_a", "01_b", "x_test.go")
	if err := os.MkdirAll(bank, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{
		code:                             "package x\n",
		filepath.Join(bank, "TRIAGE.md"): "# T\n\n## 1. One\n\nSome code.\n",
		filepath.Join(bank, "KEY.md"):    "## 1\nverdict: depends\ncue: c\nBecause.\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	if err := drill(strings.NewReader("x\nd\n\nthe caller\n40\n80%\n"), &out, time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Some code.", "one of the three words", "which one fact", "A few words", "from 50", "you said: the caller", "Because.", "80% sure", "right 1 of 1", "got 1 of 1 right"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, out.String())
		}
	}
	out.Reset()
	if err := drill(strings.NewReader(""), &out, time.Now()); err != nil || !strings.Contains(out.String(), "every case you can get today") {
		t.Errorf("a second drill on the same day: %v\n%s", err, out.String())
	}
	out.Reset()
	if err := drill(strings.NewReader("f\n"), &out, time.Now().AddDate(0, 0, 2)); err != nil || !strings.Contains(out.String(), "nothing was counted") {
		t.Errorf("input that ends early: %v\n%s", err, out.String())
	}
}

func TestDrillOpenCaseCalledBroken(t *testing.T) {
	inTempRepo(t, "TRIAGE.md", "")
	bank := filepath.Join("drills", "01_a")
	if err := os.MkdirAll(bank, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{
		filepath.Join("exercises", "01_a", "01_b", "x_test.go"): "package x\n",
		filepath.Join(bank, "TRIAGE.md"):                        "# T\n\n## 1. One\n\nSome code.\n",
		filepath.Join(bank, "KEY.md"):                           "## 1\nverdict: depends\ncue: c\nBecause.\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	if err := drill(strings.NewReader("broken\nit looks odd\n80\n"), &out, time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Which sentence above the code", "You said broken where the answer is depends: 1 of 1."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%s", want, out.String())
		}
	}
}

func TestDrillFineCaseCalledBroken(t *testing.T) {
	inTempRepo(t, "TRIAGE.md", "")
	bank := filepath.Join("drills", "01_a")
	if err := os.MkdirAll(bank, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{
		filepath.Join("exercises", "01_a", "01_b", "x_test.go"): "package x\n",
		filepath.Join(bank, "TRIAGE.md"):                        "# T\n\n## 1. One\n\nSome code.\n",
		filepath.Join(bank, "KEY.md"):                           "## 1\nverdict: fine\ncue: c\nBecause.\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	if err := drill(strings.NewReader("broken\nit looks odd\n80\n"), &out, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); !strings.Contains(got, "The cues of the cases you got wrong, in your own words where you wrote them down:\n  c: ") || strings.Contains(got, "you missed") {
		t.Errorf("a false alarm is not a miss:\n%s", got)
	}
}
