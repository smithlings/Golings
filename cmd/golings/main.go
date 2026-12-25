// Command golings runs the exercises: watch, list, verify.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/smithlings/golings/internal/donewhen"
	"github.com/smithlings/golings/internal/linediff"
	"github.com/smithlings/golings/internal/predict"
)

const marker = "// I AM NOT DONE"

const usage = `usage: go run ./cmd/golings <command>

  watch                 work through the exercises in order. It tests again each
                        time you save. Ctrl+C stops it
  watch <name>          the same from a chapter or an exercise on: watch 05_slices
  hint <name>           show the next hint for an exercise
  run <name>            test one exercise, e.g. run 03_loops/02_range_int
  list                  show which exercises are done. It tests only those without
                        the line "I AM NOT DONE"
  verify                test every exercise and show what went wrong
  drill                 five quick cases mixed from the chapters you finished

  extras                show the extra packs: what each teaches, needs and downloads
  setup <pack>          walk through the setup of a pack, and ask before each step
  setup <pack> --remove undo what setup made
                        watch and list also take a pack, and run and hint an
                        exercise of one: run postgres/01

  help                  show this text
  help authors          show the commands for people who write exercises
`

const usageAuthors = `usage: go run ./cmd/golings <command>

Commands for people who write exercises. The others are in: go run ./cmd/golings help

  verify solutions      check that every solution passes
  verify shipped        check that every exercise fails and has its marker
  verify done           check that each "Done when:" text has the names its tests use
  verify hints          check that every exercise has 2 to 4 hints
  verify compare        check the two designs and their changes in every compare/
  verify headers        check that solution headers match the exercise headers
  verify stages         check the instructions of staged exercises, and that
                        each reference passes its stage
  verify wrong          check that the tests reject every stored wrong solution
  verify sound          check that the tests accept every stored sound design
  verify judgement      check the triage, review and first-move exercises
  verify paths          check that every exercise named in a guide, README, header,
                        hint, answer or key exists
                        Each mode also takes a chapter, an exercise or a pack:
                        verify solutions 13_channels
  render <name>         rebuild a review exercise's change.diff from its code
`

func main() {
	if text := helpFor(os.Args[1:]); text != "" {
		fmt.Print(text)
		return
	}
	if err := ready(); err != nil {
		fmt.Fprintln(os.Stderr, "golings:", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch os.Args[1] {
	case "watch":
		err = watchArgs(ctx, os.Args[2:])
	case "list":
		if err = inPack(os.Args[2:], func() error { return list(ctx) }); err == nil && len(os.Args) == 2 {
			err = listPacks(ctx)
		}
	case "extras":
		err = listExtras()
	case "setup":
		err = setup(ctx, os.Args[2:], os.Stdin, os.Stdout)
	case "verify":
		only := ""
		if len(os.Args) > 3 {
			only = os.Args[3]
		}
		if len(os.Args) == 2 {
			err = verify(ctx, "exercises", only)
			break
		}
		if p, _ := packOf(os.Args[2]); p != nil {
			err = verifyIn(os.Args[2], true, func(only string) error { return verify(ctx, "exercises", only) })
			break
		}
		static := map[string]func(only string) error{
			"done":    verifyDone,
			"hints":   verifyHints,
			"headers": verifyHeaders,
			"paths":   verifyPaths,
		}
		tested := map[string]func(only string) error{
			"solutions": func(only string) error { return verify(ctx, "solutions", only) },
			"shipped":   func(only string) error { return verifyShipped(ctx, only) },
			"compare":   func(only string) error { return verifyCompare(ctx, only) },
			"stages":    func(only string) error { return verifyStages(ctx, only) },
			"wrong":     func(only string) error { return verifyWrong(ctx, only) },
			"sound":     func(only string) error { return verifySound(ctx, only) },
			"judgement": func(only string) error { return verifyJudgement(ctx, only) },
		}
		if mode := static[os.Args[2]]; mode != nil {
			err = verifyIn(only, false, mode)
		} else if mode := tested[os.Args[2]]; mode != nil {
			err = verifyIn(only, true, mode)
		} else {
			refuse("verify "+os.Args[2], "help authors")
		}
	case "run":
		if len(os.Args) < 3 {
			err = fmt.Errorf("run needs an exercise name")
			break
		}
		err = onExercise(os.Args[2], func(found string) error { return runOne(ctx, found) })
	case "hint":
		if len(os.Args) < 3 {
			err = fmt.Errorf("hint needs an exercise name")
			break
		}
		err = onExercise(os.Args[2], func(found string) error { return hint(found) })
	case "drill":
		err = drill(os.Stdin, os.Stdout, time.Now())
	case "render":
		if len(os.Args) < 3 {
			err = fmt.Errorf("render needs an exercise name")
			break
		}
		err = onExercise(os.Args[2], func(found string) error { return render(found) })
	default:
		refuse(os.Args[1], "help")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "golings:", err)
		os.Exit(1)
	}
}

// helpFor returns the text that args ask for, or "". setup has one of its own.
func helpFor(args []string) string {
	if len(args) == 0 {
		return usage
	}
	asks := args[0] == "help" || args[0] != "setup" && (slices.Contains(args, "-h") || slices.Contains(args, "--help"))
	switch {
	case !asks:
		return ""
	case slices.Contains(args, "authors"), slices.Contains(args, "verify"), slices.Contains(args, "render"):
		return usageAuthors
	}
	return usage
}

// ready returns what keeps every command from working.
func ready() error {
	if info, err := os.Stat("exercises"); err != nil || !info.IsDir() {
		return errors.New("there is no folder exercises here. Go to the golings folder, the one with go.mod, and run the command again")
	}
	if v := os.Getenv("GOLINGS_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err != nil || d <= 0 {
			return fmt.Errorf("GOLINGS_TIMEOUT is %q. It needs a number above 0 with a unit, such as 90s or 5m", v)
		}
	}
	return nil
}

// refuse ends the program because there is no such command.
func refuse(command, help string) {
	fmt.Fprintf(os.Stderr, "golings: there is no command %q. This shows all of them: go run ./cmd/golings %s\n", command, help)
	os.Exit(2)
}

type result struct {
	dir     string
	passed  bool // go test succeeded at every stage
	pending bool // the marker is still in a source file
	output  string

	unanswered []string   // questions in PREDICT.md with no answer yet
	prediction string     // the first filled-in PREDICT.md, for comparison
	stage      int        // the stage that failed, when passed is false
	stages     int        // how many stages the exercise has (1 for most)
	stageNote  string     // what to read above the failure, see failureNote
	cost       []string   // one line per stage that has passed
	refDiffs   []string   // what the reference changed in those stages, with why
	perf       []string   // benchmarks against the reference, per passed stage
	judge      *judging   // set once the tests pass in an exercise with compare/
	warnings   []string   // progress the runner failed to save under .golings/
	timedOut   bool       // go test hit testTimeout
	stopped    bool       // Ctrl+C came first, so the rest says nothing
	noCompiler bool       // go found no C compiler, so nothing was tested
	doc        *docResult // set for a triage, review or first-move exercise
	missing    string     // the service of a pack that did not answer, so nothing was tested
}

func (r result) done() bool { return r.passed && !r.pending && (r.judge == nil || r.judge.reflected) }

// exercises returns every directory under root that holds a test file or a
// judgement file (TRIAGE.md, REVIEW.md, FIRST.md), in order. A directory below
// an exercise belongs to that exercise.
func exercises(root string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if !d.IsDir() && (strings.HasSuffix(path, "_test.go") || slices.Contains(docFiles, d.Name())) {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	slices.Sort(dirs)
	return dropNested(slices.Compact(dirs)), err
}

// exercisesIn returns the exercises under root whose name starts with only,
// such as 13_channels. None at all is an error: a typo must not look like a
// check that passed.
func exercisesIn(root, only string) ([]string, error) {
	dirs, err := exercises(root)
	if err != nil {
		return nil, err
	}
	dirs = slices.DeleteFunc(dirs, func(dir string) bool { return !strings.HasPrefix(name(dir), only) })
	if len(dirs) == 0 {
		return nil, fmt.Errorf("no exercise starts with %q", only)
	}
	return dirs, nil
}

// cleanName accepts a name as the shell completes it, exercises/13_channels/.
func cleanName(part string) string {
	return strings.Trim(strings.TrimPrefix(filepath.ToSlash(part), "exercises/"), "/")
}

// errAmbiguous is a part of a name that several exercises have.
type errAmbiguous struct{ text string }

func (e errAmbiguous) Error() string { return e.text }

// findExercise turns a part of a name, such as first_campsite, into the full
// name when only one exercise contains it.
func findExercise(part string) (string, error) {
	part = cleanName(part)
	dirs, err := exercises("exercises")
	if err != nil {
		return "", err
	}
	var found []string
	for _, dir := range dirs {
		n := filepath.ToSlash(name(dir))
		if n == part {
			return n, nil
		}
		if strings.Contains(n, part) {
			found = append(found, n)
		}
	}
	switch {
	case part == "" || len(found) == 0:
		return "", fmt.Errorf("no exercise is called %q. go run ./cmd/golings list shows all names", part)
	case len(found) > 1:
		return "", errAmbiguous{fmt.Sprintf("%q fits %d exercises, such as %s and %s. Use more of the name", part, len(found), found[0], found[1])}
	}
	return found[0], nil
}

// check runs one exercise. It runs nothing while PREDICT.md has an
// unanswered question. Then it runs the tests one stage at a time: stage N
// adds the test files named *_stageN_test.go, which are built only with the
// stageN tag, so a learner sees a stage only once the one before it passes.
func check(ctx context.Context, dir string, peek bool) result {
	if kind := docKind(dir); kind != "" {
		d := checkDoc(dir, kind, time.Now(), peek)
		// A learner may miss a case and still finish. A solution may not.
		return result{dir: dir, passed: d.done && (learning(dir) || !d.missed), output: d.text, doc: &d}
	}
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
	if r.missing = serviceMissing(); r.missing != "" {
		r.output = notRun + r.missing
		return r
	}
	opened := false // the stage before n passes for the first time in this run
	for n := 1; n <= r.stages; n++ {
		args := []string{"test", "-race", "-timeout", testTimeout().String()}
		if hasBrief(dir) || startsPrograms(dir) || current != nil {
			// Go repeats a passed result from its cache, because it does not see
			// that a program which the test builds and starts has changed, or
			// what is in the database of a pack.
			args = append(args, "-count=1")
		}
		if n > 1 {
			var tags []string
			for i := 2; i <= n; i++ {
				tags = append(tags, "stage"+strconv.Itoa(i))
			}
			args = append(args, "-tags", strings.Join(tags, ","))
		}
		cmd := exec.CommandContext(ctx, "go", append(args, "./"+filepath.ToSlash(dir))...)
		cmd.Cancel = func() error { return endTests(cmd.Process) }
		// After an interrupt, do not wait for a test binary that outlives go.
		cmd.WaitDelay = time.Second
		out, err := cmd.CombinedOutput()
		r.output = string(out)
		if err != nil {
			if r.missing = missingIn(r.output); r.missing == "" {
				r.missing = serviceMissing() // it may have stopped while the tests ran
			}
			r.noCompiler = noCompiler(r.output)
			r.timedOut = stoppedByGo.MatchString(r.output)
			r.stage = n
			r.stageNote = failureNote(dir, n, r.stages, opened)
			return r
		}
		_, saved := os.Stat(stageDir(dir, n))
		opened = saved != nil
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

// endTests ends go test. On Windows it ends the test binary too, which would
// otherwise go on and keep its folder from being deleted.
func endTests(goTest *os.Process) error {
	if runtime.GOOS == "windows" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(goTest.Pid)).Run() == nil {
			return nil
		}
	}
	return goTest.Kill()
}

// quietFor is how long checkOne prints nothing.
var quietFor = 10 * time.Second

// checkOne is check for a learner who waits for the result. A first build can
// take minutes, and check prints nothing until the end. checkAll says so too.
func checkOne(ctx context.Context, dir string) result {
	stop := sayStillRunning(os.Stderr, quietFor)
	defer stop()
	return check(ctx, dir, false)
}

// sayStillRunning prints one line to w after that time, unless stop comes
// first. When stop returns, the line is printed or never will be.
func sayStillRunning(w io.Writer, after time.Duration) (stop func()) {
	return sayAfter(w, after, "Still building and testing. The first run can take a few minutes.")
}

// sayAfter is sayStillRunning for any line.
func sayAfter(w io.Writer, after time.Duration, text string) (stop func()) {
	done := make(chan struct{})
	timer := time.AfterFunc(after, func() {
		defer close(done)
		fmt.Fprintln(w, text)
	})
	return func() {
		if !timer.Stop() {
			<-done
		}
	}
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
	data, err := os.ReadFile(stageFile(dir, n))
	if err != nil {
		return ""
	}
	var note []string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(line, "//go:build"):
		case strings.HasPrefix(line, "//"):
			note = append(note, strings.TrimPrefix(strings.TrimPrefix(line, "//"), " "))
		case strings.TrimSpace(line) == "" && len(note) == 0:
		default:
			return predict.Block(strings.Join(note, "\n"))
		}
	}
	return predict.Block(strings.Join(note, "\n"))
}

// learning reports whether dir is one of the learner's exercises, as
// opposed to a solution. Only those leave a record in state.
func learning(dir string) bool {
	return strings.HasPrefix(filepath.ToSlash(dir), "exercises/")
}

// keepPrediction saves the first filled-in PREDICT.md of an exercise and
// returns the saved copy. Later edits do not replace it, because the
// run is compared with the first guess.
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

// recordStage saves the learner's code the first time stage n passes. It returns a
// line that compares the size of the learner's change with that of the reference,
// the reference's diff, and the lines of perf.txt. The benchmarks run once, when the
// stage first passes. With a result.bundle there is nothing to compare.
func recordStage(ctx context.Context, dir string, n int) (string, []string, []string, error) {
	if !learning(dir) || stageCount(dir) < 2 {
		return "", nil, nil, nil
	}
	cur := stageDir(dir, n)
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
	if _, err := os.Stat(filepath.Join(dir, "result.bundle")); err == nil {
		return "", nil, perf, nil
	}
	refA, refB := readCode(referenceDir(dir, n-1)), readCode(referenceDir(dir, n))
	line := costLine(n, readCode(stageDir(dir, n-1)), readCode(cur), refA, refB)
	if n < 2 || len(refA) == 0 || len(refB) == 0 {
		return line, nil, perf, nil
	}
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
// cur through a temporary sibling directory, so that a failed write never
// leaves a partial snapshot that a later run would take for a finished one.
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

// referenceNote returns why the reference solution's change in stage n was the
// size it was. It gives the design away, so it lies next to the reference and
// not in the test file, which a learner has open.
func referenceNote(dir string, n int) string {
	return strings.TrimSpace(readText(filepath.Join(referenceDir(dir, n), "WHY.md")))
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

// checkAll checks all of dirs. After Ctrl+C it starts nothing more, and marks what
// it has not checked to the end as stopped.
func checkAll(ctx context.Context, dirs []string) []result {
	checked, stop := showProgress(os.Stderr, len(dirs), isTerminal(os.Stderr))
	defer stop()
	results := make([]result, len(dirs))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, dir := range dirs {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = result{dir: dir, stopped: true}
			if ctx.Err() != nil {
				return
			}
			r := check(ctx, dir, true)
			r.stopped = ctx.Err() != nil && !r.passed
			results[i] = r
			if !r.stopped {
				checked()
			}
		})
	}
	wg.Wait()
	return results
}

// showProgress says on w how many of all exercises are checked, in one line that
// is written over. Anything but a terminal gets the one line of sayStillRunning.
func showProgress(w io.Writer, all int, terminal bool) (checked, stop func()) {
	if !terminal {
		return func() {}, sayStillRunning(w, quietFor)
	}
	var mu sync.Mutex
	n := 0
	fmt.Fprintf(w, "Tested 0 of %d", all)
	checked = func() {
		mu.Lock()
		defer mu.Unlock()
		n++
		fmt.Fprintf(w, "\rTested %d of %d", n, all)
	}
	return checked, func() { fmt.Fprint(w, "\r\033[K") } // clears the line
}

// stoppedAfter returns an error when Ctrl+C came before all were checked.
func stoppedAfter(results []result) error {
	left := 0
	for _, r := range results {
		if r.stopped {
			left++
		}
	}
	if left == 0 {
		return nil
	}
	return fmt.Errorf("stopped. %d of %d exercises were not tested, so they are not shown. Your work is in the files, and nothing is lost", left, len(results))
}

func name(dir string) string {
	_, after, _ := strings.Cut(filepath.ToSlash(dir), "/")
	return after
}

// list shows where the learner is. It tests only the exercises without the
// marker line: one that has it is not done, whatever its tests say.
func list(ctx context.Context) error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	results := make([]result, len(dirs))
	var without []string
	var at []int
	for i, dir := range dirs {
		switch {
		case docKind(dir) != "":
			results[i] = check(ctx, dir, true) // it reads one file and runs no test
		case hasMarker(dir):
			results[i] = untested(dir)
		default:
			without, at = append(without, dir), append(at, i)
		}
	}
	tested := []result{}
	if len(without) > 0 {
		line := testingLine(len(without))
		if isTerminal(os.Stderr) {
			line = "\r\033[K" + line // over the line that counts
		}
		stop := sayAfter(os.Stderr, moment, line)
		tested = checkAll(ctx, without)
		stop()
	}
	for i, r := range tested {
		results[at[i]] = r
	}
	done := 0
	for _, r := range results {
		if r.stopped {
			continue
		}
		if r.done() {
			done++
		}
		fmt.Printf("%-50s %s\n", label(r.dir), status(r))
	}
	if err := stoppedAfter(tested); err != nil {
		return err
	}
	fmt.Printf("\n%d/%d done\n", done, len(dirs))
	return nil
}

// moment is how long list tests before it says what it is doing.
var moment = time.Second

func testingLine(n int) string {
	if n == 1 {
		return `Testing the 1 exercise without the line "I AM NOT DONE".`
	}
	return fmt.Sprintf(`Testing the %d exercises without the line "I AM NOT DONE". This can take some minutes.`, n)
}

// untested is what can be known about an exercise with the marker when no test runs.
func untested(dir string) result {
	r := result{dir: dir, pending: true, stages: stageCount(dir)}
	if doc, err := os.ReadFile(filepath.Join(dir, "PREDICT.md")); err == nil {
		r.unanswered = predict.Unanswered(string(doc))
	}
	r.stage = reachedStage(dir, r.stages)
	// The runner keeps an order for the two designs from the moment when the tests pass.
	if _, err := os.Stat(filepath.Join(state, "choices", name(dir)+".md")); err == nil && hasCompare(dir) {
		r.judge = judge(dir)
	}
	return r
}

func status(r result) string {
	switch {
	case r.missing != "":
		return "not run (" + current.name + " is not ready)"
	case r.done():
		return "done"
	case r.doc != nil:
		return "todo (" + r.doc.status + ")"
	case r.judge != nil && !r.judge.reflected:
		return "todo (choose)"
	case len(r.unanswered) > 0:
		return "todo (predict first)"
	case r.stages > 1:
		return fmt.Sprintf("todo (stage %d of %d)", r.stage, r.stages)
	}
	return "todo"
}

func verify(ctx context.Context, root, only string) error {
	dirs, err := exercisesIn(root, only)
	if err != nil {
		return err
	}
	failed := 0
	results := checkAll(ctx, dirs)
	for _, r := range results {
		if r.stopped {
			continue
		}
		if r.passed {
			fmt.Printf("PASS  %s\n", name(r.dir))
			continue
		}
		failed++
		fmt.Printf("FAIL  %s\n%s\n", name(r.dir), indent(firstLines(r.output, 6)))
	}
	if err := stoppedAfter(results); err != nil {
		return err
	}
	fmt.Printf("\n%d passed, %d failed, %d total\n", len(dirs)-failed, failed, len(dirs))
	if failed > 0 {
		return fmt.Errorf("%d of %d failed", failed, len(dirs))
	}
	return nil
}

// verifyShipped checks the repo itself. Every exercise must fail before the
// learner edits it, and must still contain the marker that watch waits for.
func verifyShipped(ctx context.Context, only string) error {
	dirs, err := exercisesIn("exercises", only)
	if err != nil {
		return err
	}
	bad := 0
	results := checkAll(ctx, dirs)
	if err := stoppedAfter(results); err != nil {
		return err
	}
	for _, r := range results {
		switch {
		case r.doc != nil && !docBlank(r.dir):
			bad++
			fmt.Printf("ANSWERED %s (it must ship without answers)\n", name(r.dir))
		case r.doc != nil:
			fmt.Printf("ok       %s\n", name(r.dir))
		case r.missing != "":
			bad++
			fmt.Printf("NOT RUN  %s (it needs %s)\n", name(r.dir), r.missing)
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
func verifyHints(only string) error {
	dirs, err := exercisesIn("exercises", only)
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

// verifyDone checks that every exercise has a "Done when:" text, and that the
// text has the names its tests use. Whether the text is right, it cannot tell.
// A triage, review or first move has no such text and is counted apart.
func verifyDone(only string) error {
	dirs, err := exercisesIn("exercises", only)
	if err != nil {
		return err
	}
	bad, skipped := 0, 0
	for _, dir := range dirs {
		if docKind(dir) != "" {
			skipped++ // the instructions in the file say what finishes it
			continue
		}
		r, err := donewhen.Check(dir)
		switch {
		case err != nil:
			bad++
			fmt.Printf("ERROR    %s: %v\n", name(dir), err)
		case hasBrief(dir):
			if problem := briefProblem(dir); problem != "" {
				bad++
				fmt.Printf("BRIEF    %s: %s\n", name(dir), problem)
			}
		case !r.Found:
			bad++
			fmt.Printf("NO LINE  %s: no \"Done when:\" in the header\n", name(dir))
		case len(r.Missing) > 0:
			bad++
			fmt.Printf("MISSING  %s: the tests use %s\n", name(dir), strings.Join(r.Missing, ", "))
		}
	}
	checked := len(dirs) - skipped
	fmt.Printf("\n%d of %d Done when texts have the names that the tests use\n", checked-bad, checked)
	if skipped > 0 {
		fmt.Printf("%d triage, review and first-move exercises have no such text and were not checked\n", skipped)
	}
	if bad > 0 {
		return fmt.Errorf("%d exercises have no Done when text, or one that leaves out names", bad)
	}
	return nil
}

func runOne(ctx context.Context, exercise string) error {
	dir := filepath.Join("exercises", exercise)
	if _, err := os.Stat(dir); err != nil {
		return err
	}
	r := checkOne(ctx, dir)
	if ctx.Err() != nil {
		return errors.New("stopped. Your work is in the files, and nothing is lost")
	}
	report(r)
	markShown(r)
	if r.missing != "" || r.noCompiler {
		return fmt.Errorf("%s was not run", label(dir))
	}
	if !r.done() {
		return fmt.Errorf("%s is not done", label(dir))
	}
	return nil
}

func report(r result) {
	switch {
	case r.doc != nil:
		reportDoc(r)
		return
	case len(r.unanswered) > 0:
		fmt.Printf("PREDICT  %s\n\nAnswer every question in PREDICT.md before the tests run.\n", label(r.dir))
		fmt.Println("A wrong guess is fine. Comparing it with what happens is the lesson.")
		fmt.Println()
		for _, q := range r.unanswered {
			fmt.Printf("  - %s\n", q)
		}
		return
	case r.missing != "":
		fmt.Printf("NOT RUN  %s\n\nThis says nothing about your code. The exercise needs\n%s\n", label(r.dir), r.missing)
		return
	case r.noCompiler:
		fmt.Printf("NOT RUN  %s\n\n%s\n", label(r.dir), compilerHelp(runtime.GOOS))
		return
	case !r.passed:
		fmt.Printf("FAIL  %s%s\n\n", label(r.dir), stageLabel(r))
		if r.stageNote != "" {
			fmt.Printf("%s\n\n", r.stageNote)
		}
		if r.timedOut {
			fmt.Println(timeoutReport(r.output, filepath.ToSlash(r.dir)))
		} else {
			fmt.Printf("%s\n", strings.TrimRight(trimRaces(r.output), "\n"))
		}
		if line := hintLine(name(r.dir)); line != "" {
			fmt.Printf("\n%s\n", line)
		}
	case r.judge != nil && !r.judge.reflected:
		reportJudge(r)
		if r.pending {
			fmt.Printf("\nWhen you are done, delete the %q line too.\n", marker)
		}
	case r.pending:
		fmt.Printf("PASS  %s\n\nDelete the %q line to move on.\n", label(r.dir), marker)
	default:
		fmt.Printf("DONE  %s\n", label(r.dir))
	}
	if r.passed {
		for _, note := range skippedStages(r.dir, runtime.GOOS) {
			fmt.Printf("\n%s\n", note)
		}
	}
	if len(r.cost) > 0 {
		fmt.Println("\nWhat each stage cost:")
		for _, line := range r.cost {
			fmt.Printf("  %s\n", line)
		}
	}
	if len(r.cost) > 1 { // stage 1 alone has no numbers to explain
		fmt.Println("\nThis is not a grade. A small change can be a patch you will regret and a")
		fmt.Println("big one can be the right rebuild. Show your stage diffs to someone you")
		fmt.Println("trust, and ask what they would have done. Your code as it stood after")
		fmt.Printf("each stage is in %s.\n", inRepo(filepath.Join(state, "stages", name(r.dir))))
		if len(r.perf) > 0 {
			fmt.Println("\nSpeed and memory, measured once when each stage first passed:")
			for _, line := range r.perf {
				fmt.Printf("  %s\n", line)
			}
			fmt.Println("Ask whether the difference matters where the code is used, before you")
			fmt.Println("make the code harder to read for it.")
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
		fmt.Printf("Check that %s is writable. Your code is untouched.\n", inRepo(state))
	}
	if r.prediction != "" {
		fmt.Printf("\nYour first prediction (kept in %s):\n%s", inRepo(filepath.Join(state, "predictions")), predictionReport(r.dir, r.prediction, r.passed))
	}
	if r.passed {
		if note := recallNote(r.dir); note != "" {
			fmt.Printf("\nThe earlier idea behind this exercise:\n\n%s\n", note)
		}
	}
}

// predictionReport shows the learner's first answers. Once the tests pass it
// puts the ones from the solution's PREDICT.md next to them.
func predictionReport(dir, prediction string, passed bool) string {
	answers := map[string]string{}
	if passed {
		for _, s := range predict.Parse(readText(filepath.Join("solutions", name(dir), "PREDICT.md"))) {
			answers[s.Question] = s.Answer
		}
	}
	var b strings.Builder
	for _, s := range predict.Parse(prediction) {
		if s.Question == predict.Submit {
			continue
		}
		fmt.Fprintf(&b, "\n  %s\n", s.Question)
		if a := answers[s.Question]; a != "" {
			fmt.Fprintf(&b, "  You predicted:\n%s\n  The answer:\n%s\n", indent(s.Answer), indent(a))
			continue
		}
		fmt.Fprintf(&b, "%s\n", indent(s.Answer))
	}
	return b.String()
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

// watchArgs is the command watch: from the first open exercise, from the chapter or
// exercise in args, or through a pack.
func watchArgs(ctx context.Context, args []string) error {
	if len(args) == 1 {
		if p, _ := packOf(args[0]); p == nil {
			from, err := findStart(args[0])
			if err != nil {
				return err
			}
			return watchFrom(ctx, from)
		}
	}
	return inPack(args, func() error { return watch(ctx) })
}

// findStart turns the name of a chapter, such as 05_slices, 05 or slices, into its
// first exercise, and finds a single exercise as run does.
func findStart(part string) (string, error) {
	part = cleanName(part)
	dirs, err := exercises("exercises")
	if err != nil {
		return "", err
	}
	for _, dir := range dirs {
		chapter, _, _ := strings.Cut(name(dir), "/")
		number, topic, _ := strings.Cut(chapter, "_")
		if part != "" && (part == chapter || part == number || part == topic) {
			return name(dir), nil
		}
	}
	return findExercise(part)
}

func watch(ctx context.Context) error { return watchFrom(ctx, "") }

// watchFrom goes from one open exercise to the next. It leaves out all before
// from, which is the name of an exercise, or "" for the first of all.
func watchFrom(ctx context.Context, from string) error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	w := keyboard()
	// Without notes, the exercises that are done were done before the runner kept
	// any. Asking about each of them would only be a nuisance.
	old := !keepsNotes()
	for i, dir := range dirs {
		if from != "" && name(dir) < from {
			continue
		}
		for first := true; ; first = false {
			// Take the baseline before the check, so a save made while the
			// tests run counts as a change instead of joining the baseline.
			before := snapshot(dir)
			r := checkOne(ctx, dir)
			if ctx.Err() != nil {
				return nil
			}
			if isTerminal(os.Stdout) {
				fmt.Print("\033[H\033[2J") // clears the screen
			}
			fmt.Printf("golings  [%d/%d]  %s\n\n", i+1, len(dirs), inRepo(dir))
			report(r)
			if old && !r.done() {
				// Here begins what is new for the learner.
				os.MkdirAll(filepath.Join(state, "shown"), 0o755)
				old = false
			}
			explained := markShown(r)
			if r.done() {
				// The next exercise clears the screen, and nobody could read what
				// is on it for the first time.
				if explained && !(first && old) {
					_, err := w.ask(ctx, "\nPress Enter for the next exercise, or Ctrl+C to quit. ")
					if errors.Is(err, errStopped) {
						return nil
					}
				}
				break
			}
			ready := func() bool { return false }
			if r.missing != "" {
				ready = func() bool { return serviceMissing() == "" }
			}
			fmt.Println("\nWatching for changes. Ctrl+C to quit.")
			if err := waitForChange(ctx, dir, before, ready); err != nil {
				fmt.Println()
				return nil
			}
		}
	}
	if current != nil {
		fmt.Printf("\nEvery exercise of %s is done.\n", current.name)
		return nil
	}
	if from != "" {
		fmt.Printf("\nEvery exercise from %s on is done. watch without a name begins at the first one that is open.\n", from)
		return nil
	}
	fmt.Println("\nEvery exercise is done.")
	return offerPacks(ctx, w)
}

// explains reports whether the report of a finished exercise has more than the
// line DONE: our answers, the earlier idea, or what the stages cost.
func (r result) explains() bool {
	return r.doc != nil || r.prediction != "" || len(r.cost) > 0 || recallNote(r.dir) != "" ||
		len(r.warnings) > 0 || len(skippedStages(r.dir, runtime.GOOS)) > 0
}

// keepsNotes reports whether watch has come to an open exercise since the runner
// notes what a learner has seen.
func keepsNotes() bool {
	_, err := os.Stat(filepath.Join(state, "shown"))
	return err == nil
}

// markShown notes that the learner has the explanations of r on the screen. It
// reports whether that is the first time, in watch or in run. It writes nothing
// before watch has begun with the notes: one alone would make all old exercises new.
func markShown(r result) bool {
	if !r.passed || !r.explains() || !learning(r.dir) {
		return false
	}
	path := filepath.Join(state, "shown", name(r.dir))
	if _, err := os.Stat(path); err == nil {
		return false
	}
	if !keepsNotes() {
		return true
	}
	// Without the note, watch only asks once more.
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		os.WriteFile(path, nil, 0o644)
	}
	return true
}

// waitForChange polls dir until a file in it (testdata included) differs
// from the snapshot before, or until ready. It returns at once if a file
// already differs.
func waitForChange(ctx context.Context, dir, before string, ready func() bool) error {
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
			if snapshot(dir) != before || ready() {
				return nil
			}
		}
	}
}

// snapshot describes the files of the exercise in dir, and those of the
// learner's own program when the exercise has one.
func snapshot(dir string) string {
	files := filesIn(dir)
	if program := programDir(dir); program != "" {
		files += filesIn(program)
	}
	return files
}

func filesIn(dir string) string {
	var b strings.Builder
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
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
