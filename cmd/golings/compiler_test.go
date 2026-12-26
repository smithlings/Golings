package main

import (
	"strings"
	"testing"
)

func TestNoCompiler(t *testing.T) {
	for output, want := range map[string]bool{
		"go: -race requires cgo; enable cgo by setting CGO_ENABLED=1\n":                                         true,
		"# runtime/cgo\ncgo: C compiler \"gcc\" not found: exec: \"gcc\": executable file not found in $PATH\n": true,
		"# runtime/cgo\n_cgo_export.c:3:10: fatal error: stdlib.h: No such file or directory\n":                 true,
		"hello.go:30:9: undefined: fmt\n":                                false,
		"--- FAIL: TestX\n    x_test.go:9: got \"cgo\", want \"race\"\n": false,
	} {
		if got := noCompiler(output); got != want {
			t.Errorf("noCompiler(%q) = %v, want %v", output, got, want)
		}
	}
	if linux, windows := compilerHelp("linux"), compilerHelp("windows"); !strings.Contains(linux, "apt install") || !strings.Contains(windows, "MSYS2") {
		t.Errorf("compilerHelp:\n%s\n%s", linux, windows)
	}
}
