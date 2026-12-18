// Command golings runs the exercises: watch, list, verify.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/smithlings/golings/internal/donewhen"
	"github.com/smithlings/golings/internal/linediff"
	"github.com/smithlings/golings/internal/predict"
)

const marker = "// I AM NOT DONE"

// state holds what the runner records about the learner's progress:
// first predictions and the code as it stood when each stage first passed.
// It is gitignored.
const state = ".golings"

const usage = `usage: go run ./cmd/golings <command>

  watch                 work through exercises in order, re-checking on save
  list                  show progress for every exercise
  verify                check every exercise once
  verify solutions      check that every solution passes
  verify shipped        check that every exercise fails and has its marker
  verify done           check that each "Done when:" line names what its tests use
  verify hints          check that every exercise has 2 to 4 hints
  verify compare        check the two designs and their changes in every compare/
  verify headers        check that solution headers match the exercise headers
  run <name>            check one exercise, e.g. run 03_loops/02_range_int
  hint <name>           show the next hint for an exercise
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var err error
	switch os.Args[1] {
	case "watch":
		err = watch(ctx)
	case "list":
		err = list(ctx)
	case "verify":
		switch {
		case len(os.Args) == 2:
			err = verify(ctx, "exercises")
		case os.Args[2] == "solutions":
			err = verify(ctx, "solutions")
		case os.Args[2] == "shipped":
			err = verifyShipped(ctx)
		case os.Args[2] == "done":
			err = verifyDone()
		case os.Args[2] == "hints":
			err = verifyHints()
		case os.Args[2] == "compare":
			err = verifyCompare(ctx)
		case os.Args[2] == "headers":
			err = verifyHeaders()
		default:
			fmt.Fprint(os.Stderr, usage)
			os.Exit(2)
		}
	case "run":
		if len(os.Args) < 3 {
			err = fmt.Errorf("run needs an exercise name")
			break
		}
		err = runOne(ctx, os.Args[2])
	case "hint":
		if len(os.Args) < 3 {
			err = fmt.Errorf("hint needs an exercise name")
			break
		}
		err = hint(os.Args[2])
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "golings:", err)
		os.Exit(1)
	}
}

type result struct {
	dir     string
	passed  bool // go test succeeded at every stage
	pending bool // the marker is still in a source file
	output  string

	unanswered []string // questions in PREDICT.md with no answer yet
	prediction string   // the first filled-in PREDICT.md, for comparison
	stage      int      // the stage that failed, when passed is false
	stages     int      // how many stages the exercise has (1 for most)
	stageNote  string   // the instructions of the stage that failed
	cost       []string // one line per stage after the first that has passed
	refDiffs   []string // what the reference changed in those stages, with why
	perf       []string // benchmarks against the reference, per passed stage
	judge      *judging // set once the tests pass in an exercise with compare/
	warnings   []string // progress the runner failed to save under .golings/
	timedOut   bool     // go test hit testTimeout
}

func (r result) done() bool { return r.passed && !r.pending && (r.judge == nil || r.judge.reflected) }

// exercises returns every directory under root that holds a test file, in order.
func exercises(root string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(path, "_test.go") {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	slices.Sort(dirs)
	return slices.Compact(dirs), err
}

// check runs one exercise. It runs nothing while PREDICT.md has an
// unanswered question. Then it runs the tests one stage at a time: stage N
// adds the test files named *_stageN_test.go, which are built only with the
// stageN tag, so a learner sees a stage only once the one before it passes.
func check(ctx context.Context, dir string) result {
	r := result{dir: dir, pending: hasMarker(dir), stages: stageCount(dir)}
	if doc, err := os.ReadFile(filepath.Join(dir, "PREDICT.md")); err == nil {
		if r.unanswered = predict.Unanswered(string(doc)); len(r.unanswered) > 0 {
			r.output = "PREDICT.md has unanswered questions"
			return r
		}
		var err error
		if r.prediction, err = keepPrediction(dir, doc); err != nil {
			r.warnings = append(r.warnings, "could not save your prediction: "+err.Error())
		}
	}
	for n := 1; n <= r.stages; n++ {
		args := []string{"test", "-race", "-timeout", testTimeout().String()}
		if n > 1 {
			var tags []string
			for i := 2; i <= n; i++ {
				tags = append(tags, "stage"+strconv.Itoa(i))
			}
			args = append(args, "-tags", strings.Join(tags, ","))
		}
		out, err := exec.CommandContext(ctx, "go", append(args, "./"+filepath.ToSlash(dir))...).CombinedOutput()
		r.output = string(out)
		if err != nil {
			r.timedOut = strings.Contains(r.output, "panic: test timed out after")
			r.stage = n
			r.stageNote = stageNote(dir, n)
			return r
		}
		line, ref, perf, err := recordStage(ctx, dir, n)
		if err != nil {
			r.warnings = append(r.warnings, fmt.Sprintf("could not save stage %d of your code: %v", n, err))
		}
		if line != "" {
			r.cost = append(r.cost, line)
			r.refDiffs = append(r.refDiffs, ref...)
		}
		r.perf = append(r.perf, perf...)
	}
	r.passed = true
	if learning(dir) && hasCompare(dir) {
		r.judge = judge(dir)
	}
	return r
}

// stageCount returns 1 plus the highest N of any *_stageN_test.go in dir.
func stageCount(dir string) int {
	n := 1
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if s, ok := stageOf(e.Name()); ok {
			n = max(n, s)
		}
	}
	return n
}

func stageOf(file string) (int, bool) {
	base, ok := strings.CutSuffix(file, "_test.go")
	if !ok {
		return 0, false
	}
	i := strings.LastIndex(base, "_stage")
	if i < 0 {
		return 0, false
	}
	n, err := strconv.Atoi(base[i+len("_stage"):])
	return n, err == nil && n >= 2
}

// stageNote returns the comment block at the top of stage n's test file,
// below its build line. That comment is the stage's instructions.
func stageNote(dir string, n int) string {
	if n < 2 {
		return ""
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if s, ok := stageOf(e.Name()); !ok || s != n {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return ""
		}
		var note []string
		for line := range strings.Lines(string(data)) {
			line = strings.TrimRight(line, "\r\n")
			switch {
			case strings.HasPrefix(line, "//go:build"), strings.HasPrefix(line, "// Reference:"):
			case strings.HasPrefix(line, "//"):
				note = append(note, strings.TrimPrefix(strings.TrimPrefix(line, "//"), " "))
			case strings.TrimSpace(line) == "" && len(note) == 0:
			default:
				return strings.TrimSpace(strings.Join(note, "\n"))
			}
		}
		return strings.TrimSpace(strings.Join(note, "\n"))
	}
	return ""
}

// learning reports whether dir is one of the learner's exercises, as
// opposed to a solution. Only those leave a record in state.
func learning(dir string) bool {
	return strings.HasPrefix(filepath.ToSlash(dir), "exercises/")
}

// keepPrediction saves the first filled-in PREDICT.md of an exercise and
// returns the saved copy. Later edits do not replace it: the point is to
// compare the guess made before the run with what the run showed.
//
// If saving fails it still returns doc, so the run can go on, with the error.
func keepPrediction(dir string, doc []byte) (string, error) {
	if !learning(dir) {
		return "", nil
	}
	path := filepath.Join(state, "predictions", name(dir)+".md")
	if saved, err := os.ReadFile(path); err == nil {
		return string(saved), nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return string(doc), err
	}
	return string(doc), os.WriteFile(path, doc, 0o644)
}

// testTimeout is how long go test may run an exercise before it is stopped.
// A deadlock in a concurrency exercise should fail fast, not hang the
// runner for go test's default ten minutes. GOLINGS_TIMEOUT overrides it.
func testTimeout() time.Duration {
	if d, err := time.ParseDuration(os.Getenv("GOLINGS_TIMEOUT")); err == nil && d > 0 {
		return d
	}
	return time.Minute
}

// recordStage saves the learner's code the first time stage n passes. For
// n > 1 it returns a line comparing what the stage changed in the learner's
// code with what it changed in the reference solution, which keeps a copy
// per stage in testdata/reference/stageN/ under solutions/, and the
// reference's change itself, headed by the stage's "// Reference:" note.
// Only code lines count: comments and blank lines are free.
//
// When the exercise has benchmarks, it also measures the stage once, when it
// first passes, and keeps the result in perf.txt next to the snapshot.
//
// A snapshot is written to a temporary directory and renamed into place
// once complete, so a failed write never leaves a partial snapshot that a
// later run would take for a finished one.
func recordStage(ctx context.Context, dir string, n int) (string, []string, []string, error) {
	if !learning(dir) || stageCount(dir) < 2 {
		return "", nil, nil, nil
	}
	snaps := filepath.Join(state, "stages", name(dir))
	cur := filepath.Join(snaps, "stage"+strconv.Itoa(n))
	perfFile := filepath.Join(cur, "perf.txt")
	if _, err := os.Stat(cur); err != nil {
		if err := writeSnapshot(ctx, dir, cur, n); err != nil {
			return "", nil, nil, err
		}
	}
	var perf []string
	if data, err := os.ReadFile(perfFile); err == nil {
		perf = strings.Split(strings.ReplaceAll(strings.TrimSpace(string(data)), "\r\n", "\n"), "\n")
	}
	if n < 2 {
		return "", nil, perf, nil
	}
	prev := filepath.Join(snaps, "stage"+strconv.Itoa(n-1))
	mine := linediff.Files(readCode(prev), readCode(cur))
	refs := filepath.Join("solutions", name(dir), "testdata", "reference")
	refA := readCode(filepath.Join(refs, "stage"+strconv.Itoa(n-1)))
	refB := readCode(filepath.Join(refs, "stage"+strconv.Itoa(n)))
	ref := linediff.Files(refA, refB)
	line := fmt.Sprintf("stage %d touched %s of your code. The reference touched %s.", n, describe(mine), describe(ref))
	diff := []string{fmt.Sprintf("Stage %d, reference:", n)}
	if why := referenceNote(dir, n); why != "" {
		diff = append(diff, "  Why: "+why)
	}
	for _, file := range slices.Sorted(maps.Keys(refB)) {
		for _, l := range linediff.Diff(refA[file], refB[file]) {
			diff = append(diff, "    "+l)
		}
	}
	return line, diff, perf, nil
}

// writeSnapshot copies dir's sources, and its benchmark results if any, to
// cur through a temporary sibling directory.
func writeSnapshot(ctx context.Context, dir, cur string, n int) error {
	tmp := cur + ".partial"
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	if err := copySources(dir, tmp); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	if lines := measure(ctx, dir, n); lines != nil {
		data := []byte(strings.Join(lines, "\n") + "\n")
		if err := os.WriteFile(filepath.Join(tmp, "perf.txt"), data, 0o644); err != nil {
			os.RemoveAll(tmp)
			return err
		}
	}
	if err := os.Rename(tmp, cur); err != nil {
		os.RemoveAll(tmp)
		return err
	}
	return nil
}

// referenceNote returns the text after "// Reference:" in stage n's test
// file: why the reference solution's change was the size it was.
func referenceNote(dir string, n int) string {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if s, ok := stageOf(e.Name()); !ok || s != n {
			continue
		}
		data, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		for line := range strings.Lines(string(data)) {
			if why, ok := strings.CutPrefix(strings.TrimSpace(line), "// Reference:"); ok {
				return strings.TrimSpace(why)
			}
		}
	}
	return ""
}

// readCode is readSources with comments and blank lines removed.
func readCode(dir string) map[string]string {
	files := readSources(dir)
	for name, body := range files {
		files[name] = linediff.CodeOnly(body)
	}
	return files
}

func describe(s linediff.Stats) string {
	if s.Files == 0 {
		return "nothing"
	}
	files := "file"
	if s.Files > 1 {
		files = "files"
	}
	return fmt.Sprintf("+%d -%d lines in %d %s", s.Added, s.Removed, s.Files, files)
}

// readSources returns the non-test .go files directly in dir.
func readSources(dir string) map[string]string {
	files := make(map[string]string)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		if data, err := os.ReadFile(filepath.Join(dir, e.Name())); err == nil {
			files[e.Name()] = string(data)
		}
	}
	return files
}

func copySources(from, to string) error {
	if err := os.MkdirAll(to, 0o755); err != nil {
		return err
	}
	for file, body := range readSources(from) {
		if err := os.WriteFile(filepath.Join(to, file), []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func hasMarker(dir string) bool {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err == nil && bytes.Contains(data, []byte(marker)) {
			return true
		}
	}
	return false
}

func checkAll(ctx context.Context, dirs []string) []result {
	results := make([]result, len(dirs))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, dir := range dirs {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = check(ctx, dir)
		})
	}
	wg.Wait()
	return results
}

func name(dir string) string {
	_, after, _ := strings.Cut(filepath.ToSlash(dir), "/")
	return after
}

func list(ctx context.Context) error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	done := 0
	for _, r := range checkAll(ctx, dirs) {
		status := "todo"
		switch {
		case r.done():
			status = "done"
			done++
		case r.judge != nil && !r.judge.reflected:
			status = "todo (choose)"
		case r.passed:
			status = "pass (remove marker)"
		case len(r.unanswered) > 0:
			status = "todo (predict first)"
		case r.stages > 1:
			status = fmt.Sprintf("todo (stage %d of %d)", r.stage, r.stages)
		}
		fmt.Printf("%-50s %s\n", name(r.dir), status)
	}
	fmt.Printf("\n%d/%d done\n", done, len(dirs))
	return nil
}

func verify(ctx context.Context, root string) error {
	dirs, err := exercises(root)
	if err != nil {
		return err
	}
	failed := 0
	for _, r := range checkAll(ctx, dirs) {
		if r.passed {
			fmt.Printf("PASS  %s\n", name(r.dir))
			continue
		}
		failed++
		fmt.Printf("FAIL  %s\n%s\n", name(r.dir), indent(firstLines(r.output, 6)))
	}
	fmt.Printf("\n%d passed, %d failed, %d total\n", len(dirs)-failed, failed, len(dirs))
	if failed > 0 {
		return fmt.Errorf("%d of %d failed", failed, len(dirs))
	}
	return nil
}

// verifyShipped checks the repo itself. Every exercise must fail before the
// learner edits it, and must still contain the marker that watch waits for.
func verifyShipped(ctx context.Context) error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	bad := 0
	for _, r := range checkAll(ctx, dirs) {
		switch {
		case r.passed:
			bad++
			fmt.Printf("PASSES   %s (an exercise must fail as shipped)\n", name(r.dir))
		case !r.pending:
			bad++
			fmt.Printf("NOMARK   %s (missing %q)\n", name(r.dir), marker)
		default:
			fmt.Printf("ok       %s\n", name(r.dir))
		}
	}
	fmt.Printf("\n%d of %d exercises ship broken with a marker\n", len(dirs)-bad, len(dirs))
	if bad > 0 {
		return fmt.Errorf("%d exercises are not shipped correctly", bad)
	}
	return nil
}

// verifyHints checks that every exercise has between 2 and 4 hints, each
// with text under its heading.
func verifyHints() error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	bad := 0
	for _, dir := range dirs {
		all := hints(name(dir))
		empty := slices.ContainsFunc(all, func(s predict.Section) bool { return s.Answer == "" })
		if len(all) < 2 || len(all) > 4 || empty {
			bad++
			fmt.Printf("HINTS  %s: %d hints%s\n", name(dir), len(all), map[bool]string{true: ", one is empty"}[empty])
		}
	}
	fmt.Printf("\n%d of %d exercises have 2 to 4 hints\n", len(dirs)-bad, len(dirs))
	if bad > 0 {
		return fmt.Errorf("%d exercises need hints", bad)
	}
	return nil
}

// verifyDone checks every exercise that states a "Done when:" line. An
// exercise without one is counted but not failed, so the rest can be
// converted a chapter at a time.
func verifyDone() error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	bad, without := 0, 0
	for _, dir := range dirs {
		r, err := donewhen.Check(dir)
		switch {
		case err != nil:
			bad++
			fmt.Printf("ERROR    %s: %v\n", name(dir), err)
		case !r.Found:
			without++
		case len(r.Missing) > 0:
			bad++
			fmt.Printf("MISSING  %s: the tests use %s\n", name(dir), strings.Join(r.Missing, ", "))
		}
	}
	fmt.Printf("\n%d with a Done when line, %d incomplete, %d still without one\n", len(dirs)-without, bad, without)
	if bad > 0 {
		return fmt.Errorf("%d Done when lines leave out what the tests check", bad)
	}
	return nil
}

func runOne(ctx context.Context, exercise string) error {
	dir := filepath.Join("exercises", exercise)
	if _, err := os.Stat(dir); err != nil {
		return err
	}
	r := check(ctx, dir)
	report(r)
	if !r.done() {
		return fmt.Errorf("%s is not done", exercise)
	}
	return nil
}

func report(r result) {
	switch {
	case len(r.unanswered) > 0:
		fmt.Printf("PREDICT  %s\n\nAnswer every question in PREDICT.md before the tests run.\n", name(r.dir))
		fmt.Println("A wrong guess is fine. Comparing it with what happens is the lesson.")
		fmt.Println()
		for _, q := range r.unanswered {
			fmt.Printf("  - %s\n", q)
		}
		return
	case !r.passed:
		fmt.Printf("FAIL  %s%s\n\n", name(r.dir), stageLabel(r))
		if r.stageNote != "" {
			fmt.Printf("%s\n\n", r.stageNote)
		}
		if r.timedOut {
			fmt.Printf("The tests did not finish within %s and were stopped. Look for a\n", testTimeout())
			fmt.Println("deadlock or a goroutine that never returns. Set GOLINGS_TIMEOUT (say 5m)")
			fmt.Println("if the exercise really needs longer.")
			fmt.Println()
		}
		fmt.Printf("%s\n", strings.TrimRight(r.output, "\n"))
		if line := hintLine(name(r.dir)); line != "" {
			fmt.Printf("\n%s\n", line)
		}
	case r.judge != nil && !r.judge.reflected:
		reportJudge(r)
		if r.pending {
			fmt.Printf("\nWhen you are done, delete the %q line too.\n", marker)
		}
	case r.pending:
		fmt.Printf("PASS  %s\n\nDelete the %q line to move on.\n", name(r.dir), marker)
	default:
		fmt.Printf("DONE  %s\n", name(r.dir))
	}
	if len(r.cost) > 0 {
		fmt.Println("\nWhat each stage cost:")
		for _, line := range r.cost {
			fmt.Printf("  %s\n", line)
		}
		fmt.Println("\nThis is not a grade. A small change can be a patch you will regret and a")
		fmt.Println("big one can be the right rebuild. The runner cannot judge a design. People")
		fmt.Println("can: show your stage diffs to someone you trust, or post them where Go")
		fmt.Println("programmers review code, and ask what they would have done. Your code")
		fmt.Printf("as it stood after each stage is in %s.\n", filepath.Join(state, "stages", name(r.dir)))
		if len(r.perf) > 0 {
			fmt.Println("\nSpeed and memory, measured once when each stage first passed:")
			for _, line := range r.perf {
				fmt.Printf("  %s\n", line)
			}
			fmt.Println("Faster is not automatically better. Ask whether the difference matters")
			fmt.Println("for how the code is used before you trade readability for it.")
		}
		if r.passed {
			fmt.Println()
			for _, line := range r.refDiffs {
				fmt.Println(line)
			}
		}
	}
	if len(r.warnings) > 0 {
		fmt.Println("\nWarning: the runner could not save part of your progress:")
		for _, w := range r.warnings {
			fmt.Printf("  %s\n", w)
		}
		fmt.Printf("Check that %s is writable. Your code itself is untouched.\n", state)
	}
	if r.prediction != "" {
		fmt.Printf("\nYour first prediction (kept in %s):\n", filepath.Join(state, "predictions"))
		for _, s := range predict.Parse(r.prediction) {
			fmt.Printf("  %s\n%s\n", s.Question, indent(s.Answer))
		}
	}
	if r.passed {
		if note := recallNote(r.dir); note != "" {
			fmt.Printf("\nThe earlier idea behind this exercise:\n\n%s\n", note)
		}
	}
}

// recallNote returns the RECALL.md kept with the solution of a recall
// exercise. It names the earlier idea the exercise brings back, so it lives
// in solutions/ and is shown only once the tests pass.
func recallNote(dir string) string {
	data, err := os.ReadFile(filepath.Join("solutions", name(dir), "RECALL.md"))
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(data), "\n")
}

func stageLabel(r result) string {
	if r.stages < 2 {
		return ""
	}
	return fmt.Sprintf("  (stage %d of %d)", r.stage, r.stages)
}

func watch(ctx context.Context) error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	for i, dir := range dirs {
		for {
			// Take the baseline before the check, so a save made while the
			// tests run counts as a change instead of joining the baseline.
			before := snapshot(dir)
			r := check(ctx, dir)
			if ctx.Err() != nil {
				return nil
			}
			fmt.Print("\033[H\033[2J")
			fmt.Printf("golings  [%d/%d]  %s\n\n", i+1, len(dirs), dir)
			report(r)
			if r.done() {
				break
			}
			if err := waitForChange(ctx, dir, before); err != nil {
				return nil
			}
		}
	}
	fmt.Println("\nEvery exercise is done.")
	return nil
}

// waitForChange polls dir until a file in it (testdata included) differs
// from the snapshot before. It returns at once if it already differs.
func waitForChange(ctx context.Context, dir, before string) error {
	if snapshot(dir) != before {
		return nil
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if snapshot(dir) != before {
				return nil
			}
		}
	}
}

func snapshot(dir string) string {
	var b strings.Builder
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		// Directories are skipped: their mtime changes whenever a test
		// creates and removes a scratch folder inside the exercise.
		if d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			fmt.Fprintf(&b, "%s %d %d\n", path, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return b.String()
}

func firstLines(s string, n int) string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimSpace(s), "\r\n", "\n"), "\n")
	return strings.Join(lines[:min(n, len(lines))], "\n")
}

func indent(s string) string {
	return "      " + strings.ReplaceAll(s, "\n", "\n      ")
}
