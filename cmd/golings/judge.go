package main

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/smithlings/golings/internal/choose"
	"github.com/smithlings/golings/internal/linediff"
)

// A judging exercise has a compare/ directory in its solutions/ folder:
//
//	CHOOSE.md             the question, answered by the learner
//	compare/a, compare/b  two designs that pass the exercise's tests
//	compare/change.md     the requirement shown after the choice
//	compare/reasoning.md  the author's view, shown with the change
//	compare/a_changed,
//	compare/b_changed     each design changed to meet the requirement
//	compare/testdata/     the tests for the requirement
//
// compare/ has no test files of its own, so go test ./... only builds the
// designs, and the walk in exercises skips it.

// judging is how far the learner has got after the tests pass.
type judging struct {
	order     choose.Order
	status    choose.Status // of CHOOSE.md as it is now
	record    choose.Record // what was kept from the first choice
	reflected bool          // the last question is answered: done
	err       error
}

func (j *judging) revealed() bool { return j.record.First != "" }

// compareDir is where an exercise's designs live: next to its solution, so
// the answers are not beside the exercise while the learner chooses.
func compareDir(dir string) string {
	return filepath.Join("solutions", name(dir), "compare")
}

func hasCompare(dir string) bool {
	info, err := os.Stat(compareDir(dir))
	return err == nil && info.IsDir()
}

// judge reads CHOOSE.md. The first time every question before the reveal
// is answered, it keeps that copy and adds the last question to CHOOSE.md.
func judge(dir string) *judging {
	path := filepath.Join(state, "choices", name(dir)+".md")
	rec, err := choose.Load(path, func() bool { return rand.IntN(2) == 1 })
	if err != nil {
		return &judging{err: err}
	}
	j := &judging{order: rec.Order, record: rec}
	docPath := filepath.Join(dir, "CHOOSE.md")
	data, err := os.ReadFile(docPath)
	if err != nil {
		j.err = err
		return j
	}
	doc := string(data)
	j.status = choose.Read(doc)
	if !j.revealed() && j.status.Ready() {
		if j.record, err = choose.Keep(path, rec, doc); err != nil {
			j.err = err
			return j
		}
	}
	if j.revealed() {
		if withQ, added := choose.AddReflect(doc); added {
			if err := os.WriteFile(docPath, []byte(withQ), 0o644); err != nil {
				j.err = fmt.Errorf("could not add the last question to CHOOSE.md: %w", err)
				return j
			}
			j.status = choose.Read(withQ)
		}
		j.reflected = j.status.Reflected
	}
	return j
}

func reportJudge(r result) {
	j := r.judge
	cmp := compareDir(r.dir)
	if j.err != nil {
		fmt.Printf("CHOOSE  %s\n\n%v\n", name(r.dir), j.err)
		return
	}
	if !j.revealed() {
		fmt.Printf("CHOOSE  %s\n\nYour tests pass. These two versions pass the same tests.\n", name(r.dir))
		a, b := readSources(filepath.Join(cmp, j.order.Dir("A"))), readSources(filepath.Join(cmp, j.order.Dir("B")))
		fmt.Print(showVersions(a, b, readSources(r.dir), filepath.ToSlash(r.dir)))
		fmt.Println("\nAnswer the questions in CHOOSE.md. Start the first answer with A or B.")
		if j.status.BadPick {
			fmt.Println("The first answer does not start with A or B yet.")
		}
		for _, q := range j.status.Open {
			fmt.Printf("  - %s\n", q)
		}
		return
	}

	fmt.Printf("CHOOSE  %s\n\n", name(r.dir))
	fmt.Printf("You chose %s (kept in %s):\n", j.record.Choice(), inRepo(filepath.Join(state, "choices")))
	for _, s := range j.record.Why() {
		fmt.Printf("  %s\n%s\n", s.Question, indent(s.Answer))
	}
	if change, err := os.ReadFile(filepath.Join(cmp, "change.md")); err == nil {
		fmt.Printf("\nThe change:\n\n%s\n", strings.TrimRight(string(change), "\n"))
	}
	for _, label := range []string{"A", "B"} {
		d := j.order.Dir(label)
		before := readSources(filepath.Join(cmp, d))
		after := readSources(filepath.Join(cmp, d+"_changed"))
		fmt.Printf("\n%s needed %s:\n", label, describe(linediff.Files(readCode(filepath.Join(cmp, d)), readCode(filepath.Join(cmp, d+"_changed")))))
		for _, file := range slices.Sorted(maps.Keys(after)) {
			for _, l := range linediff.Diff(before[file], after[file]) {
				fmt.Printf("    %s\n", l)
			}
		}
	}
	if why, err := os.ReadFile(filepath.Join(cmp, "reasoning.md")); err == nil {
		fmt.Printf("\nWhat the author thinks:\n\n%s\n", relabel(strings.TrimRight(string(why), "\n"), j.order))
	}
	fmt.Printf("\nLast question, in CHOOSE.md: %s\n", choose.Reflect)
	fmt.Println("Any answer finishes the exercise. There is no score.")
}

// showVersions prints the two designs. A file that is the same in both comes
// first and once, or only by name when the learner has the same one in dir.
// The directory name of a design would give away which label is which, so only
// the label and the file names are shown.
func showVersions(a, b, mine map[string]string, dir string) string {
	var shared, inA, inB strings.Builder
	for _, file := range slices.Sorted(maps.Keys(a)) {
		other, both := b[file]
		own, have := mine[file]
		switch {
		case !both:
			fmt.Fprintf(&inA, "\n--- %s (only in A)\n%s", file, a[file])
		case a[file] != other:
			fmt.Fprintf(&inA, "\n--- %s\n%s", file, a[file])
		case have && own == other:
			fmt.Fprintf(&shared, "\n--- %s (the same as yours in %s)\n", file, dir)
		default:
			fmt.Fprintf(&shared, "\n--- %s\n%s", file, other)
		}
	}
	for _, file := range slices.Sorted(maps.Keys(b)) {
		if other, both := a[file]; !both {
			fmt.Fprintf(&inB, "\n--- %s (only in B)\n%s", file, b[file])
		} else if b[file] != other {
			fmt.Fprintf(&inB, "\n--- %s\n%s", file, b[file])
		}
	}
	out := "\n=== A\n" + inA.String() + "\n=== B\n" + inB.String()
	if shared.Len() > 0 {
		return "\n=== The same in A and B\n" + shared.String() + out
	}
	return out
}

// relabel replaces {a} and {b}, the placeholders reasoning.md uses for the
// two designs, with the labels the learner saw. Any other text, a plain
// "A" included, is left alone.
func relabel(text string, o choose.Order) string {
	labelOf := func(dir string) string {
		if o.Dir("A") == dir {
			return "A"
		}
		return "B"
	}
	return strings.NewReplacer("{a}", labelOf("a"), "{b}", labelOf("b")).Replace(text)
}

// verifyCompare checks every exercise with a compare/ directory: a and b
// pass the exercise's tests, the changed versions pass the change's tests,
// and the change's tests fail on a and b, so the change is real.
func verifyCompare(ctx context.Context, only string) error {
	dirs, err := exercisesIn("exercises", only)
	if err != nil {
		return err
	}
	bad, checked := 0, 0
	for _, dir := range dirs {
		if !hasCompare(dir) {
			continue
		}
		checked++
		cmp := compareDir(dir)
		current := testFiles(dir)
		change := testFiles(filepath.Join(cmp, "testdata"))
		runs := []struct {
			src   string
			what  string
			tests []string
			pass  bool
		}{
			{"a", "the exercise's tests", current, true},
			{"b", "the exercise's tests", current, true},
			{"a_changed", "the change's tests", change, true},
			{"b_changed", "the change's tests", change, true},
			{"a", "the change's tests", change, false},
			{"b", "the change's tests", change, false},
		}
		if _, err := os.Stat(filepath.Join(dir, "CHOOSE.md")); err != nil {
			bad++
			fmt.Printf("FAIL  %s: no CHOOSE.md\n", name(dir))
		}
		for _, run := range runs {
			if len(run.tests) == 0 {
				bad++
				fmt.Printf("FAIL  %s: no %s to run on compare/%s\n", name(dir), run.what, run.src)
				continue
			}
			out, err := testWith(ctx, filepath.Join(cmp, run.src), run.tests)
			switch {
			case run.pass && err != nil:
				bad++
				fmt.Printf("FAIL  %s: compare/%s fails %s\n%s\n", name(dir), run.src, run.what, indent(firstLines(out, 6)))
			case !run.pass && err == nil:
				bad++
				fmt.Printf("FAIL  %s: compare/%s already passes %s\n", name(dir), run.src, run.what)
			}
		}
	}
	fmt.Printf("\n%d exercises with compare/, %d problems\n", checked, bad)
	if bad > 0 {
		return fmt.Errorf("%d compare checks failed", bad)
	}
	return nil
}

// testFiles returns the _test.go files directly in dir.
func testFiles(dir string) []string {
	var files []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), "_test.go") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files
}

// testWith copies the sources in src and the given test files into a
// scratch package inside the module and runs go test on it. The directory
// starts with "_" so that ./... patterns never pick it up.
func testWith(ctx context.Context, src string, tests []string) (string, error) {
	tmp, err := os.MkdirTemp(".", "_compare-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if err := copySources(src, tmp); err != nil {
		return "", err
	}
	for _, t := range tests {
		data, err := os.ReadFile(t)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(tmp, filepath.Base(t)), data, 0o644); err != nil {
			return "", err
		}
	}
	out, err := exec.CommandContext(ctx, "go", "test", "-count=1", "./"+filepath.ToSlash(filepath.Clean(tmp))).CombinedOutput()
	return string(out), err
}
