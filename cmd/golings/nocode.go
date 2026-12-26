package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// An exercise that ships no code has two files next to its test. BRIEF.md says
// what the program has to do. WHERE holds the marker until the learner writes
// the folder of their own program into it.
const (
	briefFile = "BRIEF.md"
	whereFile = "WHERE"
)

func hasBrief(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, briefFile))
	return err == nil
}

// startsPrograms reports whether a test in dir runs commands. Such a test may
// build the exercise once more, and a change in its main function alone can
// leave the test binary, and with it the cached result, as it was.
func startsPrograms(dir string) bool {
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	return slices.ContainsFunc(files, func(f string) bool {
		return strings.Contains(readText(f), "exec.Command")
	})
}

// programDir returns the folder that WHERE in dir names, or "" while it names
// none that holds a Go module. watch looks at that folder twice a second, so a
// home directory written by mistake must not count.
func programDir(dir string) string {
	if !hasBrief(dir) {
		return ""
	}
	for line := range strings.Lines(readText(filepath.Join(dir, whereFile))) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if !filepath.IsAbs(line) {
			line = filepath.Join(dir, line)
		}
		real, err := filepath.EvalSymlinks(line)
		if err != nil {
			return ""
		}
		if _, err := os.Stat(filepath.Join(real, "go.mod")); err != nil {
			return ""
		}
		return real
	}
	return ""
}

// briefProblem returns what is wrong with the BRIEF.md of dir: it takes the
// place of a header, so it needs a Done when line and the same text in solutions/.
func briefProblem(dir string) string {
	brief, err := os.ReadFile(filepath.Join(dir, briefFile))
	if err != nil {
		return err.Error()
	}
	if !bytes.Contains(brief, []byte("Done when:")) {
		return "BRIEF.md has no \"Done when:\" line"
	}
	return ""
}

func briefDiffers(dir string) bool {
	return readText(filepath.Join(dir, briefFile)) != readText(filepath.Join("solutions", name(dir), briefFile))
}

// dropNested removes every directory below another one in dirs, which is
// sorted. A learner who builds a program inside an exercise may write tests for
// it, and those are not exercises of their own.
func dropNested(dirs []string) []string {
	var out []string
	for _, dir := range dirs {
		if !slices.ContainsFunc(out, func(above string) bool { return strings.HasPrefix(dir, above+string(filepath.Separator)) }) {
			out = append(out, dir)
		}
	}
	return out
}

// skippedStages returns why stages of the exercise in dir are not tested on the
// system goos. Such a stage says so in a line of its test file,
// "// Skipped on windows: <why>". Its tests call t.Skip there, and go test does
// not show that for a stage that passes.
func skippedStages(dir, goos string) []string {
	var out []string
	for n := 2; n <= stageCount(dir); n++ {
		var why []string
		for line := range strings.Lines(readText(stageFile(dir, n))) {
			line = strings.TrimSpace(line)
			first, starts := strings.CutPrefix(line, "// Skipped on "+goos+":")
			more, goesOn := strings.CutPrefix(line, "// ")
			if starts {
				why = append(why, strings.TrimSpace(first))
			} else if len(why) > 0 && goesOn {
				why = append(why, more)
			} else if len(why) > 0 {
				break
			}
		}
		if len(why) > 0 {
			out = append(out, fmt.Sprintf("Stage %d was skipped, so nothing has tested it. %s", n, strings.Join(why, "\n")))
		}
	}
	return out
}
