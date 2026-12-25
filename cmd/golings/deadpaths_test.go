package main

import (
	"slices"
	"strings"
	"testing"
)

func TestDeadPaths(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"exercises/03_loops/01_for_of/a.go":  "",
		"exercises/03_loops/03_entries/a.go": "",
		"exercises/08_json/02_dates/a.go":    "",
		"exercises/08_json/README.md":        "",
	})
	chapters, err := chaptersIn(root)
	if err != nil {
		t.Fatal(err)
	}
	const hints, guide, code = "solutions/08_json/02_dates/HINTS.md", "guides/recall.md", "exercises/03_loops/01_for_of/a.go"
	tests := []struct {
		file, text, want string
	}{
		{hints, "As in 03_loops/03_entries.", ""},
		{hints, "See 03_loops/03, 03_loops and `02_dates`.", ""},
		{hints, "../../exercises/08_json/README.md and exercises/03_loops/01_for_of/a.go", ""},
		{hints, "10_000 rows, 01_create.sql, 2026/03_old, 03/04 and NN_chapter/NN_idea", ""},
		{hints, "| 03_loops | 03_entries |", ""},
		{hints, "| 03_loops | 02_dates |", ""},
		{hints, "As in 03_loops/02_entries.", ":1: 03_loops/02_entries does not exist (there is 03_loops/03_entries)"},
		{hints, "ok\nthe loop of 03_loops/02", ":2: 03_loops/02 does not exist"},
		{hints, "See 04_loops.", ":1: 04_loops does not exist"},
		{hints, "See 01_for_of.", ":1: 01_for_of does not exist (there is 03_loops/01_for_of)"},
		{hints, "exercises/08_json/NOTES.md", ":1: exercises/08_json/NOTES.md does not exist"},
		{guide, "| 03_loops | 02_dates |", ":1: 02_dates does not exist (there is 08_json/02_dates)"},
		{guide, "| 02_dates |", ""},
		{code, `const file = "09_gone/01_old"`, ""},
		{code, "f() // as in 09_gone/01_old", ":1: 09_gone/01_old does not exist"},
		{code, " * as in 09_gone/01_old", ":1: 09_gone/01_old does not exist"},
	}
	for _, tc := range tests {
		var want []string
		if tc.want != "" {
			want = []string{tc.file + tc.want}
		}
		if got := deadPaths(root, tc.file, tc.text, chapters); !slices.Equal(got, want) {
			t.Errorf("%s: %s\n got %q\nwant %q", tc.file, tc.text, got, want)
		}
	}
}

func TestVerifyPaths(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{
		"exercises/01_x/01_y/a.go":     "// 02_a/01\n",
		"solutions/01_x/01_y/HINTS.md": "02_b/01\n",
		"drills/01_x/KEY.md":           "02_c/01\n",
		"guides/recall.md":             "02_d/01\n",
		"README.md":                    "02_e/01\n",
		"exercises/02_fine/01_z/a.go":  "// 01_x/01\n",
	})
	t.Chdir(root)
	for only, want := range map[string]string{"": "5 names", "01_x/01_y": "2 names"} {
		if err := verifyPaths(only); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("verifyPaths(%q) = %v, want %s", only, err, want)
		}
	}
	if err := verifyPaths("02_fine"); err != nil {
		t.Error(err)
	}
	if err := verifyPaths("02_fnie"); err == nil {
		t.Error("a typo looks like a check that passed")
	}
}
