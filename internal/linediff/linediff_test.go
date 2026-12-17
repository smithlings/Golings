package linediff

import "testing"

func TestLines(t *testing.T) {
	tests := []struct {
		name           string
		a, b           string
		added, removed int
	}{
		{"both empty", "", "", 0, 0},
		{"same", "a\nb\n", "a\nb\n", 0, 0},
		{"trailing newline does not count", "a\nb", "a\nb\n", 0, 0},
		{"from empty", "", "a\nb\n", 2, 0},
		{"to empty", "a\nb\n", "", 0, 2},
		{"one line changed", "a\nb\nc\n", "a\nB\nc\n", 1, 1},
		{"insert in middle", "a\nc\n", "a\nb\nc\n", 1, 0},
		{"moved line", "a\nb\nc\n", "b\nc\na\n", 1, 1},
		{"blank lines count", "a\n", "a\n\n\n", 2, 0},
		{"rewrite", "x\ny\n", "p\nq\nr\n", 3, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			added, removed := Lines(tc.a, tc.b)
			if added != tc.added || removed != tc.removed {
				t.Errorf("Lines(%q, %q) = +%d -%d, want +%d -%d", tc.a, tc.b, added, removed, tc.added, tc.removed)
			}
		})
	}
}

func TestFiles(t *testing.T) {
	tests := []struct {
		name string
		a, b map[string]string
		want Stats
	}{
		{"both nil", nil, nil, Stats{}},
		{"unchanged", map[string]string{"x.go": "a\n"}, map[string]string{"x.go": "a\n"}, Stats{}},
		{
			"one file changed, one not",
			map[string]string{"x.go": "a\n", "y.go": "b\n"},
			map[string]string{"x.go": "a\nA\n", "y.go": "b\n"},
			Stats{Added: 1, Files: 1},
		},
		{
			"file added and file deleted",
			map[string]string{"old.go": "a\nb\n"},
			map[string]string{"new.go": "c\n"},
			Stats{Added: 1, Removed: 2, Files: 2},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Files(tc.a, tc.b); got != tc.want {
				t.Errorf("Files = %+v, want %+v", got, tc.want)
			}
		})
	}
}
