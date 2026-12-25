// Package ownprogram runs a program that a learner has made in a folder of their own.
// It ends a program that does not end by itself, with everything that it has started.
package ownprogram

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode"
)

const (
	limit     = 10 * time.Second
	maxOutput = 1 << 20 // bytes, for each of the two outputs
)

var (
	errTooLong     = errors.New("The program did not end within 10 seconds, so the test stopped it. Is there a loop that never ends?")
	errTooMuch     = errors.New("The program printed more than a million characters, so the test stopped it. Is there a loop that never ends?")
	errInterrupted = errors.New("interrupted")
)

// Folder returns the first line of the file WHERE that is no comment. todo ends the
// message for a WHERE that names nothing yet.
func Folder(todo string) (string, error) {
	data, err := os.ReadFile("WHERE")
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		info, err := os.Stat(line)
		if err != nil {
			return "", fmt.Errorf("WHERE names the folder %s, and there is none (%w).\nWrite its path in full, as pwd prints it", line, err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("WHERE names a file, %s.\nWrite the folder that it is in: %s", line, filepath.Dir(line))
		}
		return line, nil
	}
	return "", errors.New("WHERE does not name the folder of your program yet. " + todo)
}

// stopped is true when a program had to be stopped. The runs after it are skipped: each
// of them could take the whole time again.
var stopped bool

// Run starts the program in dir and waits for its end. what is the command as the
// learner would type it, for the message. Tests that call Run must not be parallel.
func Run(t testing.TB, what, dir, program string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	if stopped {
		t.Skip("the program had to be stopped before")
	}
	stdout, stderr, code, err := run(limit, dir, program, args...)
	if err != nil {
		stopped = true
		t.Fatalf("%s\n%v\nIt had printed\n%s\nand on os.Stderr\n%s", what, err, Show(start(stdout)), Show(start(stderr)))
	}
	return stdout, stderr, code
}

func run(limit time.Duration, dir, program string, args ...string) (stdout, stderr string, code int, err error) {
	// The program is in a process group of its own, so Ctrl+C reaches only the test.
	interrupted, done := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer done()
	timed, cancel := context.WithTimeoutCause(interrupted, limit, errTooLong)
	defer cancel()
	ctx, stop := context.WithCancelCause(timed)
	defer stop(nil)

	cmd := exec.CommandContext(ctx, program, args...)
	out, errs := &output{full: stop}, &output{full: stop}
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, out, errs
	cmd.WaitDelay = time.Second // for the outputs, if something keeps them open
	ownGroup(cmd)
	cmd.Cancel = func() error { return endAll(cmd) }
	runErr := cmd.Run()
	if cmd.ProcessState == nil {
		return "", "", 0, runErr
	}
	endRest(cmd)
	switch cause := context.Cause(ctx); {
	case interrupted.Err() != nil:
		err = errInterrupted
	case cause == errTooMuch, cause == errTooLong && runErr != nil:
		err = cause
	}
	return string(out.text), string(errs.text), cmd.ProcessState.ExitCode(), err
}

// output keeps what the program prints, up to maxOutput.
type output struct {
	text []byte
	full context.CancelCauseFunc
}

func (o *output) Write(p []byte) (int, error) {
	if len(o.text)+len(p) > maxOutput {
		o.full(errTooMuch)
		return len(p), nil
	}
	o.text = append(o.text, p...)
	return len(p), nil
}

// start returns the first lines of a long text.
func start(text string) string {
	const lines, size = 10, 1000
	short := text
	if parts := strings.SplitAfterN(text, "\n", lines+1); len(parts) > lines {
		short = strings.Join(parts[:lines], "")
	}
	short = strings.ToValidUTF8(short[:min(len(short), size)], "")
	if len(short) < len(strings.TrimSpace(text)) {
		short = strings.TrimSuffix(short, "\n") + "\n... and more"
	}
	return short
}

// Show is text as it stands in a message: moved to the right, and with a sign for each
// character that one cannot see, such as \r.
func Show(text string) string {
	if strings.Trim(text, " \n") == "" {
		return "    (nothing)"
	}
	var b strings.Builder
	for _, r := range strings.TrimRight(text, "\n") {
		switch {
		case r == '\n':
			b.WriteString("\n    ")
		case unicode.IsPrint(r):
			b.WriteRune(r)
		default:
			b.WriteString(strings.Trim(strconv.QuoteRune(r), "'"))
		}
	}
	return "    " + b.String()
}
