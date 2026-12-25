package golines

import "testing"

func TestPatchRelease(t *testing.T) {
	for _, tt := range []struct {
		name   string
		goLine string
		want   string // "" for no warning
	}{
		{"a patch release", "go 1.27.3", "1.27.3"},
		{"the tenth patch release", "go 1.27.10", "1.27.10"},
		{"a third number that is 0", "go 1.27.0", ""},
		{"a library from 2019", "go 1.13", ""},
		{"a release candidate", "go 1.27rc1", ""},
		{"a comment behind a patch release", "go 1.26.4 // needs the fix in net/http", "1.26.4"},
		{"a comment with dots behind the version", "go 1.13 // see v1.2.3 of the docs", ""},
		{"no go line", "", ""},
		{"a tab before a patch release", "go\t1.27.3", "1.27.3"},
		{"a line that ends the Windows way", "go 1.27.3\r", "1.27.3"},
		{"a patch release only in the toolchain line", "go 1.27\n\ntoolchain go1.27.3", ""},
		{"a patch release only in a comment", "// go 1.27.3\ngo 1.27.0", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("a go.mod with %q: PatchRelease stopped the program: %v", tt.goLine, p)
				}
			}()
			gomod := "module example.org/tides\n\n" + tt.goLine + "\n\nrequire example.org/moon v1.4.2\n"
			got, ok := PatchRelease(gomod)
			if got != tt.want || ok != (tt.want != "") {
				t.Errorf("a go.mod with %q: PatchRelease = %q, %v; want %q, %v", tt.goLine, got, ok, tt.want, tt.want != "")
			}
		})
	}
}
