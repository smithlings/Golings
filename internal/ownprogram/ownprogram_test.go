package ownprogram

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestMain plays the learner's program when the first argument is one of these words.
func TestMain(m *testing.M) {
	if len(os.Args) < 2 {
		os.Exit(m.Run())
	}
	switch os.Args[1] {
	case "ends":
		fmt.Println("22:25")
		fmt.Fprintln(os.Stderr, "a reason")
		os.Exit(3)
	case "prints for ever":
		for {
			fmt.Println("again")
		}
	case "starts another and waits", "starts another and ends":
		if err := exec.Command(os.Args[0], "beats").Start(); err != nil {
			panic(err)
		}
		for !exists("beat") {
			time.Sleep(10 * time.Millisecond)
		}
		if os.Args[1] == "starts another and waits" {
			time.Sleep(time.Minute)
		}
	case "beats": // for a minute at most, if nobody ends it
		for range 3000 {
			os.WriteFile("beat", []byte(time.Now().String()), 0o600)
			time.Sleep(20 * time.Millisecond)
		}
	default:
		os.Exit(m.Run())
	}
	os.Exit(0)
}

func exists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

func TestRunReturnsWhatWasPrinted(t *testing.T) {
	out, errs, code, err := run(limit, t.TempDir(), os.Args[0], "ends")
	if out != "22:25\n" || errs != "a reason\n" || code != 3 || err != nil {
		t.Errorf("run = %q, %q, %d, %v", out, errs, code, err)
	}
}

func TestRunStopsAtTooMuchOutput(t *testing.T) {
	out, _, _, err := run(limit, t.TempDir(), os.Args[0], "prints for ever")
	if err != errTooMuch || len(out) > maxOutput {
		t.Errorf("run = %d bytes, %v, want at most %d and errTooMuch", len(out), err, maxOutput)
	}
}

func TestRunEndsWhatWasStarted(t *testing.T) {
	for how, want := range map[string]error{"starts another and waits": errTooLong, "starts another and ends": nil} {
		if want == nil && !endsRest {
			continue
		}
		dir := t.TempDir()
		_, _, _, err := run(2*time.Second, dir, os.Args[0], how)
		if !errors.Is(err, want) {
			t.Errorf("%s: error %v, want %v", how, err, want)
		}
		beat := filepath.Join(dir, "beat")
		before, err := os.ReadFile(beat)
		if err != nil {
			t.Fatalf("%s: %v", how, err)
		}
		time.Sleep(200 * time.Millisecond)
		if after, _ := os.ReadFile(beat); string(after) != string(before) {
			t.Errorf("%s: what the program had started still runs", how)
		}
	}
}

func TestFolder(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	file := filepath.Join(dir, "main.go")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ where, folder, message string }{
		{"// a comment\n" + dir + "\r\n", dir, ""},
		{"// a comment\n", "", "yet. Begin."},
		{file, "", "WHERE names a file, " + file + ".\nWrite the folder that it is in: " + dir},
		{filepath.Join(dir, "no"), "", "there is none"},
	} {
		if err := os.WriteFile("WHERE", []byte(tt.where), 0o600); err != nil {
			t.Fatal(err)
		}
		folder, err := Folder("Begin.")
		if folder != tt.folder || (err == nil) != (tt.message == "") || err != nil && !strings.Contains(err.Error(), tt.message) {
			t.Errorf("WHERE %q: %q, %v, want %q, %q", tt.where, folder, err, tt.folder, tt.message)
		}
	}
}

func TestShow(t *testing.T) {
	for text, want := range map[string]string{
		"":                        "    (nothing)",
		"1:30 caf\u00e9\r\n\t2\n": "    1:30 caf\u00e9\\r\n    \\t2",
		"\ufeff7:45":              `    \ufeff7:45`,
	} {
		if got := Show(text); got != want {
			t.Errorf("Show(%q) = %q, want %q", text, got, want)
		}
	}
	if got := start(strings.Repeat("a\n", 50)); strings.Count(got, "a\n") != 10 || !strings.HasSuffix(got, "... and more") {
		t.Errorf("start = %q, want 10 lines and a word that there is more", got)
	}
}
