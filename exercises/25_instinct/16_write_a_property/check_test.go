//go:build !mutant1 && !mutant2 && !mutant3 && !mutant4 && !mutant5 && !mutant6

package writeaproperty

// This file grades your FuzzSplit and the real Split. You can read it, but don't edit it.
//
// It does not fuzz, because a fuzzer needs time and finds other inputs on each run. It
// copies the package to a folder of its own, puts the inputs below where a fuzzer saves
// what it finds, and lets FuzzSplit replay them. To build only one program, it gives Split
// and its broken copies names of their own there, and Split becomes a variable.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

var checkInputs = []struct {
	text  string
	limit int
}{
	{"", 4},
	{"See you on Monday", 7},
	{"See you on Monday", 17},
	{"See you on Monday", 16},
	{"See you on Monday", 200},
	{"Zoë pays 20 € 🙂", 4},
	{"Zoë pays 20 € 🙂", 5},
	{"€€€€€", 4},
	{"🙂🙂🙂🙂", 7},
	{"abc🙂🙂", 6},
	{"caf\xe9 at noon", 5},
	{"\xff\xfe", 4},
	{"ab\x80\x80\x80\x80\x80\x80", 5},
	{"See you", 3},
	{"See you", 0},
	{"See you", -1},
}

// checkFiles are the files with a Split, the real one first.
var checkFiles = []string{
	"parts.go", "parts_mutant1.go", "parts_mutant2.go", "parts_mutant3.go", "parts_mutant4.go", "parts_mutant5.go",
	"parts_mutant6.go",
}

const checkChoose = `package writeaproperty

import "os"

var Split func(string, int) ([]string, error)

func init() {
	Split = map[string]func(string, int) ([]string, error){
		"parts.go": gradedSplit0, "parts_mutant1.go": gradedSplit1, "parts_mutant2.go": gradedSplit2,
		"parts_mutant3.go": gradedSplit3, "parts_mutant4.go": gradedSplit4, "parts_mutant5.go": gradedSplit5,
		"parts_mutant6.go": gradedSplit6,
	}[os.Getenv("SPLIT_FROM")]
}
`

// checkFuzzOn runs FuzzSplit with the inputs, on the Split from that file.
func checkFuzzOn(t *testing.T, dir, file string) (output string, failed bool) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), filepath.Join(dir, "fuzz.exe"), "-test.v", "-test.run=^FuzzSplit$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "SPLIT_FROM="+file)
	out, err := cmd.CombinedOutput()
	if !strings.Contains(string(out), "=== RUN   FuzzSplit") {
		if err == nil {
			t.Fatal("there is no FuzzSplit in parts_test.go")
		}
		t.Fatalf("FuzzSplit did not run: %v\n%s", err, out)
	}
	return string(out), err != nil
}

func TestCheckFuzzSplit(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if name == "check_test.go" {
			continue
		}
		code, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(code)
		if n := slices.Index(checkFiles, name); n >= 0 {
			_, text, _ = strings.Cut(text, "\n") // the line that begins with go:build
			text = strings.Replace(text, "func Split(", fmt.Sprintf("func gradedSplit%d(", n), 1)
		}
		write(name, text)
	}
	write("choose.go", checkChoose)
	write("go.mod", "module writeaproperty\n\ngo 1.27\n")
	for i, in := range checkInputs {
		write(fmt.Sprintf("testdata/fuzz/FuzzSplit/input%02d", i+1), fmt.Sprintf("go test fuzz v1\nstring(%q)\nint(%d)\n", in.text, in.limit))
	}

	// The runner tests with -race too, so the standard library is compiled that way already.
	build := exec.CommandContext(t.Context(), "go", "test", "-race", "-c", "-o", "fuzz.exe", ".")
	build.Dir = dir
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("your tests do not build with the broken copies of Split:\n%s", out)
	}

	for _, file := range checkFiles[1:] {
		if _, failed := checkFuzzOn(t, dir, file); !failed {
			t.Errorf("FuzzSplit passes on the broken Split in %s", file)
		}
	}
	if t.Failed() {
		return
	}
	if out, failed := checkFuzzOn(t, dir, checkFiles[0]); failed {
		t.Fatalf("FuzzSplit fails on all broken copies, as it should. It fails on Split in parts.go too, so either Split breaks a promise or FuzzSplit asks for more than Split promises:\n%s", checkFailures(out))
	}
	checkSplit(t)
}

// checkFailures returns the first lines that say what failed.
func checkFailures(out string) string {
	var lines []string
	for line := range strings.Lines(out) {
		if !strings.HasPrefix(strings.TrimSpace(line), "===") && !strings.Contains(line, "--- PASS") {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines[:min(len(lines), 8)], "")
}

// checkSplit tries Split with every text of up to five of these pieces.
func checkSplit(t *testing.T) {
	pieces := []string{"a", "é", "€", "🙂", "\x80", "\xff"}
	texts := []string{""}
	for from := 0; from < len(texts); from++ {
		text := texts[from]
		for limit := 4; limit < 10; limit++ {
			if broken := checkPromises(text, limit); broken != "" {
				parts, err := Split(text, limit)
				t.Fatalf("Split(%q, %d) = %q, %v. FuzzSplit did not notice that %s", text, limit, parts, err, broken)
			}
		}
		if from < 1+6+6*6+6*6*6+6*6*6*6 { // it has fewer than five pieces
			for _, piece := range pieces {
				texts = append(texts, text+piece)
			}
		}
	}
	for _, limit := range []int{3, 0, -1} {
		if parts, err := Split("abc", limit); err == nil {
			t.Fatalf("Split(\"abc\", %d) = %q and no error, want an error", limit, parts)
		}
	}
}

func checkPromises(text string, limit int) string {
	parts, err := Split(text, limit)
	if err != nil {
		return "there is an error"
	}
	if strings.Join(parts, "") != text {
		return "the parts are not the text"
	}
	for i, part := range parts {
		switch {
		case part == "":
			return "a part is empty"
		case len(part) > limit:
			return "a part is too long"
		case i < len(parts)-1 && len(part) < limit-3:
			return "a part that is not the last one is too short"
		case utf8.ValidString(text) && !utf8.ValidString(part):
			return "a character is cut in two"
		}
	}
	return ""
}
