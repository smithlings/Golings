package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/smithlings/golings/internal/linediff"
)

// shortNote is how many lines a stage's instructions may have to be printed
// again on every failed run. Longer ones are printed when the stage opens.
const shortNote = 15

// stageFile returns the first test file of stage n in dir, or "".
func stageFile(dir string, n int) string {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if s, ok := stageOf(e.Name()); ok && s == n {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

// shownNote is what a learner reads above the failed tests of stage n: its
// instructions, or where they are if they are long and the stage is not new.
func shownNote(dir string, n int, opened bool) string {
	note := stageNote(dir, n)
	if opened || strings.Count(note, "\n") < shortNote {
		return note
	}
	return fmt.Sprintf("What stage %d asks for is in the opening comment of %s.", n, filepath.ToSlash(inRepo(stageFile(dir, n))))
}

// reachedStage returns the first stage that never passed, or the last one when
// all of them did. A stage has passed when the learner's code was saved for it.
func reachedStage(dir string, stages int) int {
	if !learning(dir) {
		return 1
	}
	for n := 1; n < stages; n++ {
		if _, err := os.Stat(stageDir(dir, n)); err != nil {
			return n
		}
	}
	return stages
}

// failureNote is what a learner reads above the failed tests of stage n. When
// work on a later stage broke n, it says so and keeps the later task in sight.
func failureNote(dir string, n, stages int, opened bool) string {
	reached := reachedStage(dir, stages)
	if reached <= n {
		return shownNote(dir, n, opened)
	}
	return fmt.Sprintf("Stage %d passed earlier and fails now. Earlier stages must keep passing.\nYou have reached stage %d, and its task still stands:\n\n%s", n, reached, shownNote(dir, reached, false))
}

// stageDir is where the learner's code is kept as it was when stage n first
// passed.
func stageDir(dir string, n int) string {
	return filepath.Join(state, "stages", name(dir), "stage"+strconv.Itoa(n))
}

func referenceDir(dir string, n int) string {
	return filepath.Join("solutions", name(dir), "testdata", "reference", "stage"+strconv.Itoa(n))
}

// costLine compares what stage n changed in the learner's code, from prev to
// cur, with what it changed in the reference. Stage 1 gets no numbers: a
// learner may type before the first run, so nobody saw the code they began with.
func costLine(n int, prev, cur, refPrev, refCur map[string]string) string {
	if n < 2 {
		return "stage 1: no numbers, because it is the starting point. Each later stage is compared with the one before it."
	}
	ref := "There is no reference to compare with."
	if len(refPrev) > 0 && len(refCur) > 0 {
		// A file that the reference leaves out was not deleted, only not copied.
		kept := maps.Clone(refPrev)
		maps.DeleteFunc(kept, func(file, _ string) bool { _, ok := refCur[file]; return !ok })
		ref = fmt.Sprintf("The reference changed %s.", describe(linediff.Files(kept, refCur)))
	}
	if len(prev) == 0 {
		return fmt.Sprintf("stage %d: not counted. Your code from stage %d was not saved. %s", n, n-1, ref)
	}
	mine := linediff.Files(prev, cur)
	if mine.Files == 0 {
		return fmt.Sprintf("stage %d: your code passed it without a change. %s", n, ref)
	}
	return fmt.Sprintf("stage %d: you changed %s. %s", n, describe(mine), ref)
}

// stageProblems returns what keeps the runner from presenting the stages of
// an exercise: a stage without instructions, or a reference that cannot be
// compared with the one before it.
func stageProblems(dir string) []string {
	stages := stageCount(dir)
	if stages < 2 {
		return nil
	}
	var out []string
	shipped := readSources(dir)
	var prev map[string]string
	for n := 1; n <= stages; n++ {
		if n > 1 {
			if file := stageFile(dir, n); file == "" {
				out = append(out, fmt.Sprintf("there is no test file for stage %d", n))
			} else if stageNote(dir, n) == "" {
				out = append(out, fmt.Sprintf("%s has no opening comment: say there what stage %d asks for, the runner prints it when the stage opens", filepath.Base(file), n))
			} else if strings.Contains(readText(file), "\n// Reference:") {
				out = append(out, fmt.Sprintf("%s has a Reference line, and the learner can read it there: put it into reference/stage%d/WHY.md", filepath.Base(file), n))
			}
		}
		cur := readSources(referenceDir(dir, n))
		if len(cur) == 0 {
			out = append(out, fmt.Sprintf("reference/stage%d has no code, so the cost cannot be compared", n))
		}
		if len(prev) > 0 && len(cur) > 0 {
			for _, file := range slices.Sorted(maps.Keys(prev)) {
				if _, ok := cur[file]; !ok {
					out = append(out, fmt.Sprintf("reference/stage%d lacks %s, which reference/stage%d has", n, file, n-1))
				}
			}
			for _, file := range slices.Sorted(maps.Keys(cur)) {
				_, before := prev[file]
				if _, ok := shipped[file]; ok && !before {
					out = append(out, fmt.Sprintf("reference/stage%d lacks %s, which the exercise ships and reference/stage%d has", n-1, file, n))
				}
			}
		}
		prev = cur
	}
	return out
}

// madeByLearner names the files that a learner has to add and that are not
// code, such as an ANSWER: only the solution has them. One that a reference
// holds is left out, because then the references say when it is there.
func madeByLearner(dir string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join("solutions", name(dir)))
	if err != nil {
		return nil, err
	}
	exists := func(path ...string) bool {
		_, err := os.Stat(filepath.Join(path...))
		return err == nil
	}
	var out []string
	for _, e := range entries {
		file := e.Name()
		known := e.IsDir() || filepath.Ext(file) == ".go" || file == "HINTS.md" || exists(dir, file)
		for n := 1; n <= stageCount(dir) && !known; n++ {
			known = exists(referenceDir(dir, n), file)
		}
		if !known {
			out = append(out, file)
		}
	}
	return out, nil
}

// stageRuns puts the reference of each stage in place of the exercise and runs
// it as a learner does. It has to pass its own stage and the ones before it,
// so that the next stage opens. Each reference gets a fresh copy.
func stageRuns(ctx context.Context, dir string) ([]string, error) {
	var out []string
	made, err := madeByLearner(dir)
	if err != nil {
		return nil, err
	}
	for n := 1; n <= stageCount(dir); n++ {
		err := withOverlay(dir, referenceDir(dir, n), func(scratch string) error {
			// The learner has answered PREDICT.md before any test runs.
			if doc, err := os.ReadFile(filepath.Join("solutions", name(dir), "PREDICT.md")); err == nil {
				if err := os.WriteFile(filepath.Join(scratch, "PREDICT.md"), doc, 0o644); err != nil {
					return err
				}
			}
			for _, file := range made {
				data, err := os.ReadFile(filepath.Join("solutions", name(dir), file))
				if err != nil {
					return err
				}
				if err := os.WriteFile(filepath.Join(scratch, file), data, 0o644); err != nil {
					return err
				}
			}
			r := check(ctx, scratch, true)
			switch {
			case r.passed || r.stage > n:
			case len(r.unanswered) > 0:
				out = append(out, "the solution's PREDICT.md has unanswered questions")
			default:
				out = append(out, fmt.Sprintf("a learner with the code of reference/stage%d does not get past stage %d: %s\n%s", n, r.stage, failureReason(r.output), indent(firstLines(r.output, 12))))
			}
			return ctx.Err()
		})
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

// verifyStages checks the stage instructions and references of every staged
// exercise, and runs the references one at a time.
func verifyStages(ctx context.Context, only string) error {
	dirs, err := exercisesIn("exercises", only)
	if err != nil {
		return err
	}
	staged, bad := 0, 0
	for _, dir := range dirs {
		if stageCount(dir) < 2 {
			continue
		}
		staged++
		problems := stageProblems(dir)
		if len(problems) == 0 {
			if problems, err = stageRuns(ctx, dir); err != nil {
				return fmt.Errorf("%s: %w", name(dir), err)
			}
		}
		if len(problems) > 0 {
			bad++
		}
		for _, p := range problems {
			fmt.Printf("STAGES  %s: %s\n", name(dir), p)
		}
	}
	fmt.Printf("\n%d staged exercises checked, %d with problems\n", staged, bad)
	if bad > 0 {
		return fmt.Errorf("%d staged exercises have problems", bad)
	}
	return nil
}
