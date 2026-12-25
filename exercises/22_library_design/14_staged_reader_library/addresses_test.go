package addresses

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const may = `# Customers in May
Ada Berg | Hill Street 5 | Oslo

  Jonas Lie|Harbour Road 12  |  Bergen
#Kim Sato | moved away
Zoë Meyer | Am Markt 1 | Kiel
Lea Wolf | Dock Road 3 #12 | Oslo`

var wantMay = []Address{
	{"Ada Berg", "Hill Street 5", "Oslo"},
	{"Jonas Lie", "Harbour Road 12", "Bergen"},
	{"Zoë Meyer", "Am Markt 1", "Kiel"},
	{"Lea Wolf", "Dock Road 3 #12", "Oslo"},
}

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "may.txt")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadFile(t *testing.T) {
	got, err := ReadFile(write(t, may))
	if err != nil || !slices.Equal(got, wantMay) {
		t.Errorf("ReadFile = %q, %v, want %q", got, err, wantMay)
	}
	if got, err := ReadFile(write(t, "# nobody yet\n")); err != nil || len(got) != 0 {
		t.Errorf("ReadFile of a file without addresses = %q, %v, want none and no error", got, err)
	}
}

// badLines have their mistake in line 4.
var badLines = map[string]string{
	"two parts":     "Bo Lund | Oslo",
	"four parts":    "Bo Lund | Hill Street 7 | 2nd floor | Oslo",
	"an empty part": "Bo Lund | | Oslo",
}

func TestReadFileWithABadLine(t *testing.T) {
	for name, line := range badLines {
		path := write(t, "# May\n\nAda Berg | Hill Street 5 | Oslo\n"+line+"\nJonas Lie | Harbour Road 12 | Bergen\n")
		got, err := ReadFile(path)
		if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(strings.ReplaceAll(err.Error(), path, ""), "4") {
			t.Errorf("line 4 has %s: ReadFile returned the error %v, want one with the path and the number of the line", name, err)
		}
		if len(got) != 0 {
			t.Errorf("line 4 has %s: ReadFile returned an error and also %q", name, got)
		}
	}
}

func TestReadFileThatDoesNotExist(t *testing.T) {
	if _, err := ReadFile(filepath.Join(t.TempDir(), "june.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadFile returned %v for a file that does not exist, want an error that wraps fs.ErrNotExist", err)
	}
}

func TestReadFileWithALongLine(t *testing.T) {
	want := Address{"Ada Berg", strings.Repeat("x", 9_900), "Oslo"}
	got, err := ReadFile(write(t, "# May\nAda Berg | "+want.Street+" | Oslo\n"))
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("line 2 is an address with 9,900 letters in the street: ReadFile returned %d addresses and the error %v, want this one", len(got), err)
	}
}

// A new file gets the lowest number that is free, so files that stay open push it up.
// Windows gives no such numbers. There t.TempDir fails when it cannot delete an open file.
func TestFileIsClosed(t *testing.T) {
	for name, content := range map[string]string{"a good file": may, "a file with a bad line": "Bo Lund | Oslo\n"} {
		path := write(t, content)
		before := nextNumber(t, path)
		for range 20 {
			ReadFile(path)
		}
		if open := nextNumber(t, path) - before; open > 0 && runtime.GOOS != "windows" {
			t.Errorf("%s was read 20 times, and it is still open %d times", name, open)
		}
	}
}

func nextNumber(t *testing.T, path string) int {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	return int(f.Fd())
}
