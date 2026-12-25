package proof

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	after "github.com/smithlings/golings/solutions/24_idioms/15_review_tidy_up/testdata/after"
	before "github.com/smithlings/golings/solutions/24_idioms/15_review_tidy_up/testdata/before"
)

// folder writes the files and counts how many of them are open at once.
type folder struct {
	fs.FS
	open, most int
}

type file struct {
	fs.File
	in *folder
}

func newFolder(t *testing.T, files map[string]string) *folder {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &folder{FS: os.DirFS(dir)}
}

func (d *folder) Open(name string) (fs.File, error) {
	f, err := d.FS.Open(name)
	if err != nil || !strings.HasSuffix(name, ".txt") {
		return f, err
	}
	d.open++
	d.most = max(d.most, d.open)
	return file{f, d}, nil
}

func (f file) Close() error {
	f.in.open--
	return f.File.Close()
}

func TestTheHighestValueIsRefused(t *testing.T) {
	d := newFolder(t, map[string]string{"a.txt": "2026-05-01 9999\n"})
	if got, err := before.Report(d); err != nil || got[0].Months["2026-05"] != 9999 {
		t.Errorf("before: Report = %v, %v, want 9999 litres", got, err)
	}
	if _, err := after.Report(d); err == nil {
		t.Error("after: Report took 9999 litres")
	}
}

func TestAllFilesStayOpen(t *testing.T) {
	files := map[string]string{}
	for i := range 300 {
		files[fmt.Sprintf("%03d.txt", i)] = "2026-05-01 1\n"
	}
	d := newFolder(t, files)
	if _, err := before.Report(d); err != nil || d.most != 1 {
		t.Errorf("before: %d files were open at once, %v, want 1", d.most, err)
	}
	if _, err := after.Report(d); err != nil || d.most != 300 {
		t.Errorf("after: %d files were open at once, %v, want all 300", d.most, err)
	}
	if d.open != 0 {
		t.Errorf("%d files are still open after Report returned", d.open)
	}
}

// The number of the line is all that an error loses.
func TestTheLineNumberIsGone(t *testing.T) {
	for _, line := range []string{"2026-05-02", "2026-05-0 7", "x 1", "", "2026-05-02 many", "2026-05-02 -1", "2026-05-02 10000"} {
		d := newFolder(t, map[string]string{"a.txt": "2026-05-01 120\n" + line + "\n"})
		_, old := before.Report(d)
		_, now := after.Report(d)
		if old == nil || now == nil || !strings.Contains(old.Error(), "line 2: ") || strings.Replace(old.Error(), "line 2: ", "", 1) != now.Error() {
			t.Errorf("%q: before %v, after %v", line, old, now)
		}
	}
}

// Everything else is the same: the first day of a month, the order, an empty file, a
// line that is too long for the Scanner, and a day in strange characters.
func TestTheRestIsTheSame(t *testing.T) {
	for _, content := range []string{
		"2026-04-30 1\n2026-05-01 2\n2026-05-02 0\n2026-05-03 9998\n", "", "2026-05-01 5",
		strings.Repeat("9", 70_000), "2026-é-01 7\n",
	} {
		d := newFolder(t, map[string]string{"b.txt": content, "a.txt": "2026-05-01 1\n"})
		old, oldErr := before.Report(d)
		now, nowErr := after.Report(d)
		if fmt.Sprint(oldErr) != fmt.Sprint(nowErr) {
			t.Errorf("%.20q: before %v, after %v", content, oldErr, nowErr)
		}
		if fmt.Sprint(old) != fmt.Sprint(now) {
			t.Errorf("%.20q: before %v, after %v", content, old, now)
		}
	}
}
