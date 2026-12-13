// Command golings runs the exercises: watch, list, verify.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const marker = "// I AM NOT DONE"

const usage = `usage: go run ./cmd/golings <command>

  watch                 work through exercises in order, re-checking on save
  list                  show progress for every exercise
  verify                check every exercise once
  verify solutions      check that every solution passes
  verify shipped        check that every exercise fails and has its marker
  run <name>            check one exercise, e.g. run 03_loops/02_range_int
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
	passed  bool // go test succeeded
	pending bool // the marker is still in a source file
	output  string
}

func (r result) done() bool { return r.passed && !r.pending }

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

func check(ctx context.Context, dir string) result {
	cmd := exec.CommandContext(ctx, "go", "test", "-race", "./"+filepath.ToSlash(dir))
	out, err := cmd.CombinedOutput()
	r := result{dir: dir, passed: err == nil, output: string(out)}
	r.pending = hasMarker(dir)
	return r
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
		case r.passed:
			status = "pass (remove marker)"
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
	case !r.passed:
		fmt.Printf("FAIL  %s\n\n%s\n", name(r.dir), r.output)
	case r.pending:
		fmt.Printf("PASS  %s\n\nDelete the %q line to move on.\n", name(r.dir), marker)
	default:
		fmt.Printf("DONE  %s\n", name(r.dir))
	}
}

func watch(ctx context.Context) error {
	dirs, err := exercises("exercises")
	if err != nil {
		return err
	}
	for i, dir := range dirs {
		for {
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
			if err := waitForChange(ctx, dir); err != nil {
				return nil
			}
		}
	}
	fmt.Println("\nEvery exercise is done.")
	return nil
}

// waitForChange polls dir until a file in it (testdata included) is modified.
func waitForChange(ctx context.Context, dir string) error {
	before := snapshot(dir)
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
		if info, err := d.Info(); err == nil {
			fmt.Fprintf(&b, "%s %d %d\n", path, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return b.String()
}

func firstLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.Join(lines[:min(n, len(lines))], "\n")
}

func indent(s string) string {
	return "      " + strings.ReplaceAll(s, "\n", "\n      ")
}
