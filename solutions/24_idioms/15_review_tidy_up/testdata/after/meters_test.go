package meters

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestReport(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "hill-street-5.txt", "2026-04-30 310\n2026-05-01 340\n2026-05-02 0\n2026-05-03 295\n")
	write(t, dir, "mill-lane-2.txt", "2026-05-01 120\n")
	got, err := Report(os.DirFS(dir))
	want := []House{
		{"hill-street-5", map[string]int{"2026-04": 310, "2026-05": 635}},
		{"mill-lane-2", map[string]int{"2026-05": 120}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Report = %v, %v, want %v", got, err, want)
	}
}

func TestReportWithABadLine(t *testing.T) {
	for _, line := range []string{"2026-05-02", "2 May 300", "2026-05-02 many", "2026-05-02 -1", "2026-05-02 12000"} {
		dir := t.TempDir()
		write(t, dir, "mill-lane-2.txt", "2026-05-01 120\n"+line+"\n")
		got, err := Report(os.DirFS(dir))
		if err == nil || !strings.Contains(err.Error(), "mill-lane-2.txt") || got != nil {
			t.Errorf("%q: Report = %v, %v, want an error that names the file", line, got, err)
		}
	}
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
