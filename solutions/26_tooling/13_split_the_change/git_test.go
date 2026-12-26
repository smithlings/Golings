package splitthechange

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// This file opens result.bundle in a temporary folder. It never looks at the repo of the
// course, and it leaves out the settings that git has on this computer.

// commit is one commit in the bundle.
type commit struct{ hash, subject string }

func (c commit) String() string { return fmt.Sprintf("%.7s %q", c.hash, c.subject) }

// history is a clone of result.bundle. The commits from testdata/history.bundle are in it
// too, under refs/course/.
type history struct {
	t   *testing.T
	dir string
	env []string // for git
	tip string   // the learner's last commit
}

// handIn ends a failure that a commit made after the bundle can have repaired.
const handIn = "If you have committed since, hand in again: the bundle does not follow your clone"

// withoutGit returns the environment without variables such as GIT_DIR.
func withoutGit() []string {
	return slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "GIT_") })
}

// openResult clones result.bundle.
func openResult(t *testing.T) *history {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("git is not installed, and this exercise needs it")
	}
	// go test repeats an old result unless a file that the test itself has read changed.
	if _, err := os.ReadFile("result.bundle"); errors.Is(err, os.ErrNotExist) {
		t.Fatal("no result.bundle yet: make your commits in the clone, then hand them in with the last command in doc.go. Run it in the course's folder, because $PWD stands for the folder you are in")
	} else if err != nil {
		t.Fatal(err)
	}
	result, err := filepath.Abs("result.bundle")
	if err != nil {
		t.Fatal(err)
	}
	given, err := filepath.Abs(filepath.Join("testdata", "history.bundle"))
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	settings := filepath.Join(home, "settings")
	// Without this, fetch leaves a process behind that still writes while the folder is deleted.
	if err := os.WriteFile(settings, []byte("[maintenance]\n\tauto = false\n[gc]\n\tauto = 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := &history{t: t, dir: t.TempDir(), env: append(withoutGit(), "HOME="+home, "XDG_CONFIG_HOME="+home,
		"GIT_CONFIG_GLOBAL="+settings, "GIT_CONFIG_NOSYSTEM=1", "GIT_ATTR_NOSYSTEM=1", "LC_ALL=C")}
	heads, err := h.try("bundle", "list-heads", result)
	if err != nil {
		t.Fatalf("git cannot read result.bundle: %s", heads)
	}
	if !strings.Contains(heads, " HEAD") {
		t.Fatalf("result.bundle does not say which commit is your last one. Create it again, with --all at the end. It holds:\n%s", heads)
	}
	clone := filepath.Join(h.dir, "clone")
	if out, err := h.try("clone", "-q", "-n", result, clone); err != nil {
		t.Fatalf("git cannot clone result.bundle. Create it again with the last command in doc.go, exactly as it is there. git says:\n%s", out)
	}
	h.dir = clone
	h.git("fetch", "-q", given, "+refs/heads/*:refs/course/*")
	h.tip = h.git("rev-parse", "HEAD")
	if _, err := h.try("merge-base", h.tip, "refs/course/main"); err != nil {
		t.Fatal("result.bundle comes from another repo, because none of the old commits is in it: run the last command in doc.go exactly as it is there, with git -C and the folder of your clone")
	}
	return h
}

// try runs git in the clone and returns what it prints.
func (h *history) try(args ...string) (string, error) {
	cmd := exec.CommandContext(h.t.Context(), "git", args...)
	cmd.Dir, cmd.Env = h.dir, h.env
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// git is try for commands that cannot fail in a sound clone.
func (h *history) git(args ...string) string {
	h.t.Helper()
	out, err := h.try(args...)
	if err != nil {
		h.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return out
}

// commits returns the commits that git log finds, oldest first.
func (h *history) commits(which ...string) []commit {
	h.t.Helper()
	var list []commit
	args := append([]string{"log", "--reverse", "--topo-order", "--format=%H %s"}, which...)
	for line := range strings.Lines(h.git(args...)) {
		hash, subject, _ := strings.Cut(strings.TrimSpace(line), " ")
		list = append(list, commit{hash, subject})
	}
	return list
}

// checkOld fails the test if a commit of this branch, as it was given, is not in the history.
func (h *history) checkOld(branch string) {
	h.t.Helper()
	if lost := h.commits("refs/course/"+branch, "--not", h.tip); len(lost) > 0 {
		h.t.Fatalf("the commit %v was there when you began, and is not in the history of your last commit any more. Others already have it. \"Lose a commit and get it back\" in the README of this chapter shows how to find it", lost[0])
	}
}

// build builds the program as it is in c and returns its path.
func (h *history) build(c commit) (program string, err error) {
	h.t.Helper()
	h.git("checkout", "-q", "--force", c.hash)
	program = filepath.Join(h.t.TempDir(), "program")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	cmd := exec.CommandContext(h.t.Context(), "go", "build", "-buildvcs=false", "-o", program, ".")
	cmd.Dir, cmd.Env = h.dir, append(withoutGit(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		var lines []string
		for line := range strings.Lines(string(out)) {
			if !strings.HasPrefix(line, "#") {
				lines = append(lines, strings.TrimSpace(line))
			}
		}
		return "", fmt.Errorf("the commit %v does not build: %s", c, strings.Join(lines, "; "))
	}
	return program, nil
}

// holds returns the first file of the commit that was built last with text in it, or "".
func (h *history) holds(text string) string {
	h.t.Helper()
	files, err := filepath.Glob(filepath.Join(h.dir, "*.go"))
	if err != nil {
		h.t.Fatal(err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			h.t.Fatal(err)
		}
		if bytes.Contains(data, []byte(text)) {
			return filepath.Base(file)
		}
	}
	return ""
}

// output runs program and returns what it prints, with one space instead of a line end.
func (h *history) output(program string, args ...string) string {
	h.t.Helper()
	out, err := exec.CommandContext(h.t.Context(), program, args...).CombinedOutput()
	if _, ok := errors.AsType[*exec.ExitError](err); err != nil && !ok {
		h.t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(out)), " ")
}
