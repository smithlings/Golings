// Package gotool runs the go command for exercises that check a whole
// module: the nested modules under testdata/ in the packages and project
// layout chapters.
package gotool

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Try runs `go args...` in dir with extra environment variables and returns
// the combined output. It never goes online: a wrong import path has to fail
// here and at once, not on somebody's server.
func Try(dir string, env []string, args ...string) (string, error) {
	out, err := command(dir, env, args).CombinedOutput()
	return string(out), err
}

func command(dir string, env, args []string) *exec.Cmd {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off", "GOFLAGS="+modFlag(dir), "CGO_ENABLED=0")
	cmd.Env = append(cmd.Env, env...)
	return cmd
}

// modFlag lets the go command complete the go.mod and go.sum of a nested
// module, but not those of this repo: with -mod=mod even go doc adds lines to
// the learner's go.sum.
func modFlag(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "-mod=readonly"
	}
	for {
		if _, err := os.Stat(filepath.Join(abs, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "-mod=mod"
		}
		abs = parent
	}
	if _, err := os.Stat(filepath.Join(abs, "internal", "gotool", "gotool.go")); err == nil {
		return "-mod=readonly"
	}
	return "-mod=mod"
}

// Run runs `go args...` in dir and returns its standard output. If it fails, Run
// stops the test with all that it printed. Notes on standard error are left out:
// go doc writes some for each module that was never downloaded.
func Run(t testing.TB, dir string, args ...string) string {
	t.Helper()
	var out, notes bytes.Buffer
	cmd := command(dir, nil, args)
	cmd.Stdout, cmd.Stderr = &out, &notes
	if err := cmd.Run(); err != nil {
		t.Fatalf("go %s in %s failed:\n%s%s", strings.Join(args, " "), dir, &out, &notes)
	}
	return out.String()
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
		if !filepath.IsAbs(path) {
			continue // a note such as "go: finding module for package ..."
		}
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
	return Try(outsider, nil, "build", "./...")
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
// match the toolchain line in go.mod. 26_tooling/03_slow_report refuses to run on
// any other one, because a new release can change which function is hot.
const Release = "go1.27.5"

// RequireRelease stops the test unless it runs on Release. An older Go
// switches to Release by itself through the toolchain line in go.mod, unless
// GOTOOLCHAIN is set to local.
func RequireRelease(t testing.TB) {
	t.Helper()
	if got := releaseOf(runtime.Version()); got != Release {
		t.Fatalf("this exercise's answer was worked out on %s and you are running %s. Run it with GOTOOLCHAIN=%s",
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
