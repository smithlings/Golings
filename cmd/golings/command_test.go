package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestCommand starts the program as a learner does, and looks at what a person or a
// script gets: the exit code, the output and the messages.
func TestCommand(t *testing.T) {
	program := filepath.Join(t.TempDir(), "golings")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	soundModule(t, map[string]string{
		"exercises/01_x/02_z/z.go":      "// I AM NOT DONE\n\npackage z\n",
		"exercises/01_x/02_z/z_test.go": "package z\n\nimport \"testing\"\n\nfunc TestZ(t *testing.T) { t.Error(\"zero is missing\") }\n",
	})
	repo, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name, dir, env, args string
		code                 int
		stdout, stderr       string // a part of it, or "" for nothing at all
	}{
		{"no argument", repo, "", "", 0, "usage: go run ./cmd/golings", ""},
		{"help", repo, "", "help", 0, "help authors", ""},
		{"help for authors", repo, "", "help authors", 0, "verify wrong", ""},
		{"-h after verify", repo, "", "verify -h", 0, "verify wrong", ""},
		{"--help", repo, "", "--help", 0, "usage: go run ./cmd/golings", ""},
		{"-h after a command", repo, "", "run -h", 0, "usage: go run ./cmd/golings", ""},
		{"help of setup", repo, "", "setup --help", 0, "usage: go run ./cmd/golings setup", ""},
		{"help in another folder", t.TempDir(), "", "help", 0, "usage: go run ./cmd/golings", ""},
		{"wrong command", repo, "", "wacht", 2, "", `no command "wacht"`},
		{"wrong mode", repo, "", "verify 01_x", 2, "", "help authors\n"},
		{"wrong name", repo, "", "run nowhere", 1, "", `no exercise is called "nowhere"`},
		{"another folder", t.TempDir(), "", "list", 1, "", "Go to the golings folder"},
		{"timeout without a unit", repo, "GOLINGS_TIMEOUT=5", "list", 1, "", `GOLINGS_TIMEOUT is "5"`},
		{"an exercise that fails", repo, "", "run 02_z", 1, "zero is missing", "01_x/02_z is not done"},
		{"an exercise that passes", repo, "GOLINGS_TIMEOUT=2m", "run 01_y", 0, "DONE  01_x/01_y", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), program, strings.Fields(tt.args)...)
			cmd.Dir = tt.dir
			cmd.Env = append(os.Environ(), "GOLINGS_TIMEOUT=")
			if tt.env != "" {
				cmd.Env = append(cmd.Env, tt.env)
			}
			var stdout, stderr strings.Builder
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
				t.Fatal(err)
			}
			if got := cmd.ProcessState.ExitCode(); got != tt.code {
				t.Errorf("exit code %d, want %d", got, tt.code)
			}
			for _, s := range []struct{ name, got, want string }{{"stdout", stdout.String(), tt.stdout}, {"stderr", strings.ReplaceAll(stderr.String(), stillRunning, ""), tt.stderr}} {
				if s.want == "" && s.got != "" || !strings.Contains(s.got, s.want) {
					t.Errorf("%s has\n%s\nwant %q in it, or nothing", s.name, s.got, s.want)
				}
			}
			if strings.Contains(stdout.String(), "\033") {
				t.Errorf("escape codes in a pipe:\n%q", stdout.String())
			}
		})
	}
	t.Run("watch into a pipe", func(t *testing.T) {
		write(t, "exercises/01_x/02_z", map[string]string{"z.go": "package z\n", "z_test.go": "package z\n"})
		out, err := exec.CommandContext(t.Context(), program, "watch").CombinedOutput()
		if err != nil || !strings.Contains(string(out), "Every exercise is done.") || strings.Contains(string(out), "\033") {
			t.Errorf("watch: %v\n%q", err, out)
		}
	})
}

func TestVerifyDone(t *testing.T) {
	for _, tt := range []struct {
		name, header string
		ok           bool
	}{
		{"names it", "// Done when: Double works.\n", true},
		{"leaves out a name", "// Done when: it works.\n", false},
		{"no line", "// Doubles a number.\n", false},
	} {
		soundModule(t, map[string]string{
			"exercises/01_x/01_y/y.go":      tt.header + "package y\n\nfunc Double(n int) int { return 2 * n }\n",
			"exercises/01_x/01_z/TRIAGE.md": "# T\n",
		})
		if err := os.Remove("exercises/01_x/01_y/y_stage2_test.go"); err != nil {
			t.Fatal(err)
		}
		if err := verifyDone("01_x/01"); (err == nil) != tt.ok {
			t.Errorf("%s: verifyDone = %v, want ok %v", tt.name, err, tt.ok)
		}
	}
}
