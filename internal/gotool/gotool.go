// Package gotool runs the go command for exercises that check a whole
// module: the nested modules under testdata/ in the packages and project
// layout chapters.
package gotool

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Try runs `go args...` in dir with extra environment variables and returns
// the combined output.
func Try(dir string, env []string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "CGO_ENABLED=0")
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Run runs `go args...` in dir and stops the test with the output if it fails.
func Run(t testing.TB, dir string, args ...string) string {
	t.Helper()
	out, err := Try(dir, nil, args...)
	if err != nil {
		t.Fatalf("go %s in %s failed:\n%s", strings.Join(args, " "), dir, out)
	}
	return out
}

// Packages lists the packages of the module in dir, relative to the module
// root ("." for the root package): directory to package name. It works on
// modules that do not build yet.
func Packages(t testing.TB, dir string) map[string]string {
	t.Helper()
	out := Run(t, dir, "list", "-e", "-f", "{{.Dir}} {{.Name}}", "./...")
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	pkgs := make(map[string]string)
	for line := range strings.Lines(strings.TrimSpace(out)) {
		path, name, _ := strings.Cut(strings.TrimSpace(line), " ")
		rel, err := filepath.Rel(abs, path)
		if err != nil {
			t.Fatal(err)
		}
		pkgs[filepath.ToSlash(rel)] = name
	}
	return pkgs
}

// ImportFrom builds a throwaway module outside dir that imports importPath
// from the module in dir, the way another team's code would. It returns the
// build output and error: an error means the import was refused.
func ImportFrom(t testing.TB, dir, importPath string) (string, error) {
	t.Helper()
	modPath := strings.TrimSpace(Run(t, dir, "list", "-m"))
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	outsider := t.TempDir()
	gomod := "module example.com/outsider\n\ngo 1.27\n\nrequire " + modPath +
		" v0.0.0\n\nreplace " + modPath + " => " + abs + "\n"
	main := "package main\n\nimport _ \"" + importPath + "\"\n\nfunc main() {}\n"
	for name, body := range map[string]string{"go.mod": gomod, "main.go": main} {
		if err := os.WriteFile(filepath.Join(outsider, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return Try(outsider, []string{"GOPROXY=off"}, "build", "./...")
}

// CheckLayout reports every way the module in dir breaks the layout rules
// taught in the project layout chapter:
//
//   - go.mod is at the root of the project
//   - there is no src/ directory at any depth
//   - no package is named utils, util, common, helpers, misc or shared
//   - a main package is at the root or at cmd/<name>/
func CheckLayout(t testing.TB, dir string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		t.Errorf("no go.mod at the project root")
	}
	var srcDirs []string
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() && d.Name() == "src" {
			srcDirs = append(srcDirs, path)
		}
		return nil
	})
	for _, path := range srcDirs {
		t.Errorf("%s: remove the src/ directory and move its contents up, because the directory with go.mod is already the source root", path)
	}
	banned := []string{"utils", "util", "common", "helpers", "misc", "shared"}
	for rel, name := range Packages(t, dir) {
		if slices.Contains(banned, name) {
			t.Errorf("%s: package %s collects unrelated code. Split it into packages named for what they provide", rel, name)
		}
		parent, _ := filepath.Split(rel)
		if name == "main" && rel != "." && parent != "cmd/" {
			t.Errorf("%s: a main package belongs at the root or at cmd/<name>/", rel)
		}
	}
}

// Release is the Go release this repo's answers were computed on. It must
// match the toolchain line in go.mod. Some exercises have answers that a new
// release can change (how many standard packages declare a function, which
// function a profile shows as hot), so they refuse to run on any other one.
const Release = "go1.27.5"

// RequireRelease stops the test unless it runs on Release. An older Go
// switches to Release by itself through the toolchain line in go.mod, unless
// GOTOOLCHAIN is set to local.
func RequireRelease(t testing.TB) {
	t.Helper()
	if got := releaseOf(runtime.Version()); got != Release {
		t.Fatalf("this exercise's answer was worked out on %s and you are running %s. Run it with GOTOOLCHAIN=%s, or unset GOTOOLCHAIN so go.mod picks it",
			Release, got, Release)
	}
}

// releaseOf trims build suffixes such as "-X:nodwarf5" from runtime.Version.
func releaseOf(v string) string {
	if i := strings.IndexAny(v, "- "); i >= 0 {
		return v[:i]
	}
	return v
}
