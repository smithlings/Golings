// Package hours_test runs the program whose folder is in WHERE and looks at what it prints.
// It does not read the code. BRIEF.md says what the program has to do.
package hours_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/ownprogram"
)

// program is the learner's program, built once for all tests.
var program string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "hours")
	if err == nil {
		program = filepath.Join(tmp, "hours.exe") // Windows needs the ending, the others allow it
		err = build(program)
	}
	code := 1
	if err != nil {
		fmt.Println(err)
	} else {
		code = m.Run()
	}
	os.RemoveAll(tmp)
	os.Exit(code)
}

func build(program string) error {
	dir, err := ownprogram.Folder("BRIEF.md says how to begin")
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		return fmt.Errorf("there is no go.mod in %s. Run go mod init hours there", dir)
	}
	run := func(args ...string) (string, error) {
		cmd := exec.Command("go", args...)
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOWORK=off")
		out, err := cmd.CombinedOutput()
		if err != nil {
			err = fmt.Errorf("go %s in %s: %w\n%s", args[0], dir, err, out)
		}
		return strings.TrimSpace(string(out)), err
	}
	name, err := run("list", "-f", "{{.Name}}", ".")
	if err == nil && name != "main" {
		return fmt.Errorf("the files in %s begin with package %s. A program needs package main", dir, name)
	}
	if err == nil {
		_, err = run("build", "-o", program, ".")
	}
	return err
}

// run starts the program in a folder of its own. ownprogram stops it after 10 seconds.
func run(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	what := "hours"
	for _, a := range args {
		what += " " + filepath.Base(a)
	}
	if len(args) == 1 {
		if text, err := os.ReadFile(args[0]); err == nil {
			what += ", with this in the file\n" + ownprogram.Show(string(text))
		}
	}
	return ownprogram.Run(t, what, t.TempDir(), program, args...)
}

// file writes text into a new file and returns its path.
func file(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func adds(t *testing.T, name, text, want string) {
	t.Helper()
	out, errs, code := run(t, file(t, name, text))
	lines := strings.Split(strings.TrimSpace(out), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if code == 0 && regexp.MustCompile(`(^|[^\d:])`+want+`$`).MatchString(last) {
		return
	}
	more := ""
	if code != 0 || strings.TrimSpace(errs) != "" {
		more = fmt.Sprintf("\nIt ended with the exit code %d, want 0. On os.Stderr:\n%s", code, ownprogram.Show(errs))
	}
	t.Errorf("hours %s, with this in the file\n%s\nprinted\n%s\nwant %s at the end of the last line%s", name, ownprogram.Show(text), ownprogram.Show(out), want, more)
}

// weekWorks is false until TestWeek has passed. The other tests wait for it, so that you
// read one message at a time while you build the program.
var weekWorks bool

func needsWeek(t *testing.T) {
	t.Helper()
	if !weekWorks {
		t.Skip("TestWeek comes first")
	}
}

func TestWeek(t *testing.T) {
	adds(t, "week.txt", "7:45 Monday\n8:10 Tuesday\n6:30 Wednesday, left early\n", "22:25")
	weekWorks = !t.Failed()
}

func TestOtherFiles(t *testing.T) {
	needsWeek(t)
	adds(t, "march 2026.txt", "0:20 mail\n0:30\n", "0:50")
	adds(t, "one-line", "12:00 the whole day", "12:00")
	adds(t, "empty-lines.txt", "\n1:30 garden\n\n   \n2:30 garden\n\n", "4:00")
	adds(t, "from-windows.txt", "1:30 garden\r\n\r\n2:30\r\n", "4:00")
	adds(t, "spaces.txt", "1:15   at 8:30, by bus\n", "1:15")
}

func TestTotal(t *testing.T) {
	needsWeek(t)
	adds(t, "long.txt", strings.Repeat("8:01 work\n", 5), "40:05")
	adds(t, "year.txt", strings.Repeat("7:59 work\n", 200), "1596:40")
	adds(t, "nothing-yet.txt", "", "0:00")
}

// refuses starts the program with args that it cannot work with.
func refuses(t *testing.T, why, reason string, args ...string) {
	t.Helper()
	out, errs, code := run(t, args...)
	if strings.Contains(errs, "goroutine 1 [") {
		t.Errorf("%s: the program crashed. Look at what is wrong before you use it:\n%s", why, ownprogram.Show(strings.ReplaceAll(errs, "\t", "    ")))
		return
	}
	if code == 0 || strings.TrimSpace(out) != "" || strings.TrimSpace(errs) == "" || !strings.Contains(errs, reason) {
		want := "a reason"
		if reason != "" {
			want = fmt.Sprintf("a reason with %q in it", reason)
		}
		t.Errorf("%s: want an exit code other than 0, nothing on the normal output, and on os.Stderr %s.\nThe exit code was %d\non the normal output:\n%s\non os.Stderr:\n%s",
			why, want, code, ownprogram.Show(out), ownprogram.Show(errs))
	}
}

func TestFileName(t *testing.T) {
	needsWeek(t)
	refuses(t, "started without a file name", "")
	week := file(t, "week.txt", "7:45 Monday\n")
	refuses(t, "started with two file names", "", week, week)
	refuses(t, "a file that is not there", "wekk.txt", "wekk.txt")
}

func TestLineWithoutATime(t *testing.T) {
	needsWeek(t)
	for _, line := range []string{"Monday 7:45", "7.45 Monday", "7:5 Monday", "7:60 Monday", "7:123", "-1:30 Monday", "-0:30 Monday", "+7:45 Monday", "7:+5 Monday", ":30 Monday", "7: Monday", "seven:30", "vacation"} {
		text := "7:45 Friday\n" + line + "\n8:10 Sunday\n"
		refuses(t, "a file with the line "+line, line, file(t, "week.txt", text))
	}
}
