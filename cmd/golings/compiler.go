package main

import "strings"

// noCompiler reports whether go stopped because the race detector has no C compiler.
// Go's own message says to set CGO_ENABLED, which does not help.
func noCompiler(output string) bool {
	return strings.Contains(output, "-race requires cgo; enable cgo") ||
		strings.HasPrefix(output, "# runtime/cgo\n") || // gcc or the headers of C are missing
		strings.Contains(output, "\n# runtime/cgo\n")
}

// compilerHelp says how to get one. On macOS the race detector needs none.
func compilerHelp(goos string) string {
	how := "Debian, Ubuntu: sudo apt install build-essential. Fedora: sudo dnf install gcc."
	if goos == "windows" {
		how = "Install MSYS2, then gcc in it, and add its folder to Path."
	}
	return `This says nothing about your code. The tests need a C compiler, gcc, and Go found none that works.
` + how + `
Then open a new terminal and try again. Every step: guides/getting-started.md`
}
