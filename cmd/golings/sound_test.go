package main

import (
	"os"
	"path/filepath"
	"testing"
)

// soundModule changes to a module with one solved exercise of two stages:
// Double, and from stage 2 on Triple. 02_z has no sound design.
func soundModule(t *testing.T, design map[string]string) {
	t.Helper()
	wrongModule(t, nil)
	files := map[string]string{
		"y.go":              "package y\n\nfunc Double(n int) int { return 2 * n }\n\nfunc Triple(n int) int { return 3 * n }\n",
		"y_stage2_test.go":  "//go:build stage2\n\n// Stage 2.\n\npackage y\n\nimport \"testing\"\n\nfunc TestTriple(t *testing.T) {\n\tif got := Triple(2); got != 6 {\n\t\tt.Errorf(\"Triple(2) = %d, want 6\", got)\n\t}\n}\n",
		"y_test.go":         "package y\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\tif got := Double(2); got != 4 {\n\t\tt.Errorf(\"Double(2) = %d, want 4\", got)\n\t}\n}\n",
		"testdata/ignore.x": "",
	}
	put := func(path, body string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for file, body := range files {
		put("solutions/01_x/01_y/"+file, body)
		put("exercises/01_x/01_y/"+file, body)
	}
	put("exercises/01_x/02_z/z_test.go", "package z\n")
	for file, body := range design {
		put(file, body)
	}
}

func TestVerifySound(t *testing.T) {
	const at = "solutions/01_x/01_y/testdata/sound/"
	const both = "package y\n\nfunc Double(n int) int { return n + n }\n\nfunc Triple(n int) int { return n + n + n }\n"
	const one = "package y\n\nfunc Double(n int) int { return n + n }\n"
	tests := []struct {
		name  string
		files map[string]string
		only  string
		ok    bool
	}{
		{"accepted", map[string]string{at + "adds/y.go": "// Sound: adds.\n" + both}, "01_x/01_y", true},
		{"a copy and a new file", map[string]string{at + "adds/y.go": one, at + "adds/more.go": "// Sound: two files.\npackage y\n\nfunc Triple(n int) int { return n + n + n }\n"}, "01_x", true},
		{"refused by a test", map[string]string{at + "adds/y.go": "// Sound: adds.\npackage y\n\nfunc Double(n int) int { return n + n }\n\nfunc Triple(n int) int { return n }\n"}, "", false},
		{"refused by vet", map[string]string{at + "adds/y.go": "// Sound: adds.\npackage y\n\nfunc Double(n int) int { n = n; return n + n }\n\nfunc Triple(n int) int { return 3 * n }\n"}, "", false},
		{"stops at stage 1 and does not say so", map[string]string{at + "adds/y.go": "// Sound: adds.\n" + one}, "", false},
		{"stops at stage 1", map[string]string{at + "adds/y.go": "// Sound up to stage 1: adds.\n" + one}, "", true},
		{"stops after the last stage", map[string]string{at + "adds/y.go": "// Sound up to stage 2: adds.\n" + both}, "", false},
		{"says nothing", map[string]string{at + "adds/y.go": "// Sound\n" + both}, "", false},
		{"no first line", map[string]string{at + "adds/y.go": both}, "", false},
		{"not a directory", map[string]string{at + "y.go": "// Sound: adds.\n" + both}, "", false},
		{"brings its own test", map[string]string{at + "adds/y.go": "// Sound: adds.\n" + both, at + "adds/y_test.go": "package y\n"}, "", false},
		{"in exercises", map[string]string{"exercises/01_x/01_y/testdata/sound/adds/y.go": "// Sound: adds.\n" + both}, "", false},
		{"none", nil, "01_x/02_z", true},
		{"filter matches nothing", nil, "02", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			soundModule(t, tc.files)
			if err := verifySound(t.Context(), cleanName(tc.only)); (err == nil) != tc.ok {
				t.Errorf("verifySound = %v, want ok %v", err, tc.ok)
			}
			noScratch(t)
		})
	}
}
