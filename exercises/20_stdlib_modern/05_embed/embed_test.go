package embed

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestWelcome(t *testing.T) {
	t.Chdir(t.TempDir()) // run from somewhere else, as an installed binary would
	got, err := Welcome(Student{Name: "Ada", First: "01_hello"})
	if err != nil {
		t.Fatalf("Welcome from another directory: %v, want no error", err)
	}
	want := "Welcome to golings, Ada!\nYour first exercise is 01_hello.\n"
	if got != want {
		t.Errorf("Welcome = %q, want %q", got, want)
	}
}

// TestShippedBinary builds a program with -trimpath, so it carries no source
// paths, and runs it from an empty directory. Only data compiled into the
// binary can still be found.
func TestShippedBinary(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", "{{.ImportPath}}", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	importPath := strings.TrimSpace(string(out))

	probe, err := os.MkdirTemp(".", "probe")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(probe) })
	src := `package main

import (
	"fmt"
	"os"

	pkg "` + importPath + `"
)

func main() {
	got, err := pkg.Welcome(pkg.Student{Name: "Ada", First: "01_hello"})
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Print(got)
}
`
	if err := os.WriteFile(filepath.Join(probe, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "welcome")
	if runtime.GOOS == "windows" {
		bin += ".exe" // Windows will not run a program without it
	}
	build := exec.Command("go", "build", "-trimpath", "-o", bin, "./"+filepath.Base(probe))
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}

	run := exec.Command(bin)
	run.Dir = t.TempDir()
	b, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("shipped binary: %v\n%s\nwant the file inside the binary", err, b)
	}
	want := "Welcome to golings, Ada!\nYour first exercise is 01_hello.\n"
	if string(b) != want {
		t.Errorf("binary printed %q, want %q", b, want)
	}
}
