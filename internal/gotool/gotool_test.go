package gotool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseOf(t *testing.T) {
	for in, want := range map[string]string{
		"go1.27.5":                 "go1.27.5",
		"go1.27.5-X:nodwarf5":      "go1.27.5",
		"go1.28rc1 X:boringcrypto": "go1.28rc1",
		"devel go1.29-abc":         "devel",
	} {
		if got := releaseOf(in); got != want {
			t.Errorf("releaseOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReleaseMatchesGoMod(t *testing.T) {
	data, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "\ntoolchain "+Release+"\n") {
		t.Errorf("go.mod has no line %q: keep it and gotool.Release in step", "toolchain "+Release)
	}
}

func TestModFlag(t *testing.T) {
	nested := t.TempDir()
	if err := os.WriteFile(nested+"/go.mod", []byte("module example.com/nested\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for dir, want := range map[string]string{
		".":     "-mod=readonly",
		"../..": "-mod=readonly",
		nested:  "-mod=mod",
	} {
		if got := modFlag(dir); got != want {
			t.Errorf("modFlag(%q) = %q, want %q", dir, got, want)
		}
	}
}

func TestRunLeavesOutNotes(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":  "module example.com/notes\n",
		"main.go": "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n\tfmt.Fprintln(os.Stderr, \"a note\")\n\tfmt.Println(\"the answer\")\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := Run(t, dir, "run", "."); got != "the answer\n" {
		t.Errorf("Run = %q, want only the standard output", got)
	}
}
