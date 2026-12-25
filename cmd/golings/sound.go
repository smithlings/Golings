package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// soundLine is the first line of a sound design. It says how the design
// differs from the solution, and up to which stage it goes if not to the last.
var soundLine = regexp.MustCompile(`\bSound(?: up to stage (\d+))?: +(\S.*)`)

// verifySound runs the tests of each exercise on the other sound designs kept
// in solutions/<name>/testdata/sound/<short-name>/ and fails if they refuse
// one. An exercise without any is fine. The designs run one at a time.
func verifySound(ctx context.Context, only string) error {
	dirs, err := exercisesIn("exercises", only)
	if err != nil {
		return err
	}
	checked, bad := 0, 0
	for _, dir := range dirs {
		if _, err := os.Stat(filepath.Join(dir, "testdata", "sound")); err == nil {
			bad++
			fmt.Printf("SHOWN    %s: testdata/sound belongs in solutions/, here the learner sees it\n", name(dir))
		}
		sol := filepath.Join("solutions", name(dir))
		designs, _ := os.ReadDir(filepath.Join(sol, "testdata", "sound"))
		for _, d := range designs {
			checked++
			label := name(dir) + "  " + d.Name()
			design := filepath.Join(sol, "testdata", "sound", d.Name())
			upTo, err := checkSoundFiles(dir, sol, design)
			if err != nil {
				bad++
				fmt.Printf("FILES    %s: %v\n", label, err)
				continue
			}
			problem, output, err := runSound(ctx, sol, design, upTo)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				return fmt.Errorf("%s: %w", label, err)
			}
			if problem != "" {
				bad++
				fmt.Printf("REFUSED  %s: %s\n%s\n", label, problem, indent(firstLines(output, 12)))
				continue
			}
			fmt.Printf("ok       %s\n", label)
		}
	}
	fmt.Printf("\n%d sound designs checked, %d problems\n", checked, bad)
	if bad > 0 {
		return fmt.Errorf("%d problems with sound designs", bad)
	}
	return nil
}

// checkSoundFiles checks what the design in dir says about itself and returns
// the last stage it goes to. A design may not bring its own copy of a test
// that the learner does not write.
func checkSoundFiles(exercise, sol, dir string) (upTo int, err error) {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return 0, errors.New("a design is a directory of its own under testdata/sound/")
	}
	if tests, _ := filepath.Glob(filepath.Join(sol, "*_test.go")); len(tests) == 0 {
		return 0, errors.New("the exercise has no tests to run on it")
	}
	stages := stageCount(sol)
	noted := false
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, "_test.go") {
			given, err1 := os.ReadFile(filepath.Join(exercise, rel))
			solved, err2 := os.ReadFile(filepath.Join(sol, rel))
			if err1 == nil && err2 == nil && bytes.Equal(given, solved) {
				return fmt.Errorf("%s is a test the learner does not write, leave it out", filepath.ToSlash(rel))
			}
		}
		first, _, _ := strings.Cut(string(data), "\n")
		m := soundLine.FindStringSubmatch(first)
		if m == nil || noted {
			return nil
		}
		noted, upTo = true, stages
		if m[1] != "" {
			upTo, _ = strconv.Atoi(m[1])
			if upTo < 1 || upTo >= stages {
				return fmt.Errorf("it goes up to stage %s, and the exercise has %d", m[1], stages)
			}
		}
		return nil
	})
	if err == nil && !noted {
		err = errors.New(`no file starts with a comment "// Sound: <how it differs from our solution>"`)
	}
	return upTo, err
}

// runSound vets the design and runs the tests on it, up to and including
// stage upTo. The problem is "" when the design passes.
func runSound(ctx context.Context, sol, dir string, upTo int) (problem, output string, err error) {
	err = withOverlay(sol, dir, func(scratch string) error {
		var tags []string
		for n := 2; n <= stageCount(sol); n++ {
			if n <= upTo {
				tags = append(tags, "stage"+strconv.Itoa(n))
			} else if file := stageFile(scratch, n); file != "" {
				if err := os.Remove(file); err != nil {
					return err
				}
			}
		}
		cmd := exec.CommandContext(ctx, "go", "vet", "-tags", strings.Join(tags, ","), "./"+filepath.ToSlash(scratch))
		if out, err := cmd.CombinedOutput(); err != nil {
			problem, output = "go vet refuses it", string(out)
			return nil
		}
		r := check(ctx, scratch, true)
		switch {
		case r.passed:
		case len(r.unanswered) > 0:
			problem, output = "the solution's PREDICT.md has unanswered questions", r.output
		case r.timedOut:
			problem, output = "the tests did not finish", r.output
		default:
			problem, output = failureReason(r.output), r.output
			if r.stages > 1 {
				problem = fmt.Sprintf("stage %d, %s", r.stage, problem)
			}
		}
		return nil
	})
	return problem, output, err
}
