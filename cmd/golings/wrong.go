package main

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// The first line of a wrong solution says what is wrong with it. The second
// form is for an exercise whose lesson is that the compiler refuses the code.
const (
	wrongNote        = "Wrong: "
	wrongNoCompile   = "Wrong, must not compile: "
	wrongScratchName = "_wrong-"
)

// verifyWrong runs the tests of each exercise on the wrong solutions kept in
// solutions/<name>/testdata/wrong/<short-name>/ and fails if one of them
// passes. Only exercises whose name starts with only are checked. They run
// one at a time.
func verifyWrong(ctx context.Context, only string) error {
	pattern := filepath.Join("solutions", "*", "*", "testdata", "wrong", "*")
	if current != nil { // a pack has no chapters
		pattern = filepath.Join("solutions", "*", "testdata", "wrong", "*")
	}
	all, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}
	checked, bad := 0, 0
	for _, dir := range all {
		sol := filepath.Dir(filepath.Dir(filepath.Dir(dir)))
		if !strings.HasPrefix(name(sol), only) {
			continue
		}
		label := name(sol) + "  " + filepath.Base(dir)
		checked++
		noCompile, err := checkWrongFiles(sol, dir)
		if err != nil {
			bad++
			fmt.Printf("FILES    %s: %v\n", label, err)
			continue
		}
		r, err := runWrong(ctx, sol, dir)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		if r.passed && len(skippedStages(sol, runtime.GOOS)) > 0 {
			fmt.Printf("skipped  %s: a stage of this exercise is not tested on %s\n", label, runtime.GOOS)
			continue
		}
		if why := notShown(dir, runtime.GOOS); r.passed && why != "" {
			fmt.Printf("skipped  %s: %s\n", label, why)
			continue
		}
		status, problem := judgeWrong(r, noCompile)
		if problem == "" {
			fmt.Printf("ok       %s: %s\n", label, failureReason(r.output))
			continue
		}
		bad++
		fmt.Printf("%-8s %s: %s\n", status, label, problem)
		if !r.passed {
			fmt.Println(indent(firstLines(r.output, 6)))
		}
	}
	fmt.Printf("\n%d wrong solutions checked, %d problems\n", checked, bad)
	if checked == 0 {
		return fmt.Errorf("no wrong solution matches %q", only)
	}
	if bad > 0 {
		return fmt.Errorf("%d wrong solutions are not caught for the right reason", bad)
	}
	return nil
}

// notShown returns why the tests cannot show on goos what is wrong in dir, from
// a line such as "// Not on darwin: <why>" right below the first one.
func notShown(dir, goos string) string {
	found := ""
	// checkWrongFiles has read all these files, so there is no error to look at.
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		for line := range strings.Lines(readText(p)) {
			if !strings.HasPrefix(line, "//") {
				break
			}
			if why, ok := strings.CutPrefix(line, "// Not on "+goos+": "); ok {
				found = strings.TrimSpace(why)
				return fs.SkipAll
			}
		}
		return nil
	})
	return found
}

// judgeWrong returns a status and a problem, or two empty strings when the
// tests rejected the wrong solution the way they should. A build failure
// proves nothing about the tests, so it counts only where it is the lesson.
func judgeWrong(r result, noCompile bool) (status, problem string) {
	built := !buildFailed(r.output)
	switch {
	case r.missing != "":
		return "NOT RUN", "it needs " + r.missing
	case r.passed:
		return "PASSES", "the tests accept it"
	case len(r.unanswered) > 0:
		return "PREDICT", "the solution's PREDICT.md has unanswered questions"
	case r.timedOut:
		return "TIMEOUT", "the tests hang instead of failing"
	case !built && !noCompile:
		return "BUILD", "it does not build, so the tests never ran"
	case built && noCompile:
		return "BUILDS", "it builds, and its first line says it must not"
	}
	return "", ""
}

// buildFailed reports whether go test itself could not build or vet the
// package. Tests that build something of their own print indented output.
func buildFailed(output string) bool {
	for line := range strings.Lines(output) {
		line = strings.TrimSpace(strings.TrimPrefix(line, "FAIL\t"))
		if strings.HasPrefix(line, module) && (strings.HasSuffix(line, "[build failed]") || strings.HasSuffix(line, "[setup failed]")) {
			return true
		}
	}
	return false
}

// failureReason picks the line of go test output that says why it failed,
// so a reader can see whether it is the intended reason.
func failureReason(output string) string {
	first := ""
	inTest := false
	for line := range strings.Lines(output) {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "==="):
		case strings.HasPrefix(line, "--- FAIL"):
			inTest = true
			if first == "" {
				first = line
			}
		case inTest, strings.HasPrefix(line, "panic:"), strings.HasPrefix(line, "WARNING: DATA RACE"):
			return line
		case first == "":
			first = line
		}
	}
	return first
}

// checkWrongFiles checks that dir holds only files that differ from the
// solution's, and that one of them says on its first line what is wrong.
func checkWrongFiles(sol, dir string) (noCompile bool, err error) {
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
		if same, err := os.ReadFile(filepath.Join(sol, rel)); err == nil && bytes.Equal(same, data) {
			return fmt.Errorf("%s is the same as in the solution, leave it out", filepath.ToSlash(rel))
		}
		first, _, _ := strings.Cut(string(data), "\n")
		if strings.Contains(first, wrongNote) || strings.Contains(first, wrongNoCompile) {
			noted = true
			noCompile = noCompile || strings.Contains(first, wrongNoCompile)
		}
		return nil
	})
	if err == nil && !noted {
		err = fmt.Errorf("no file starts with a comment \"// %s<what is wrong>\"", wrongNote)
	}
	return noCompile, err
}

// runWrong checks the solution with the wrong files over it like a learner's
// exercise.
func runWrong(ctx context.Context, sol, dir string) (r result, err error) {
	err = withOverlay(sol, dir, func(scratch string) error {
		r = check(ctx, scratch, true)
		return nil
	})
	return r, err
}

// withOverlay copies the solution to a scratch package inside the module, lays
// the files of dir over it, and calls use with the copy, which is gone when
// withOverlay returns.
func withOverlay(sol, dir string, use func(scratch string) error) (err error) {
	tmp, err := os.MkdirTemp(".", wrongScratchName)
	if err != nil {
		return err
	}
	defer func() {
		if rmErr := removeScratch(tmp); err == nil {
			err = rmErr
		}
	}()
	scratch := filepath.Join(filepath.Clean(tmp), filepath.FromSlash(name(sol)))
	if err := os.CopyFS(scratch, os.DirFS(sol)); err != nil {
		return err
	}
	for _, kept := range []string{"wrong", "sound"} {
		if err := os.RemoveAll(filepath.Join(scratch, "testdata", kept)); err != nil {
			return err
		}
	}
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
		to := filepath.Join(scratch, rel)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		return os.WriteFile(to, data, 0o644)
	})
	if err != nil {
		return err
	}
	from := module + filepath.ToSlash(sol)
	if err := rewriteImports(scratch, from, module+filepath.ToSlash(scratch)); err != nil {
		return err
	}
	return use(scratch)
}

// removeScratch deletes dir. Windows can hold the files of a program for a moment
// after its end, so there it tries again for about two seconds.
func removeScratch(dir string) error {
	err := os.RemoveAll(dir)
	for try := 0; err != nil && runtime.GOOS == "windows" && try < 20; try++ {
		time.Sleep(100 * time.Millisecond)
		err = os.RemoveAll(dir)
	}
	return err
}

// rewriteImports points imports of the package at from, or below it, to the
// copy at to. An external test package would otherwise test the original.
func rewriteImports(dir, from, to string) error {
	old := []string{`"` + from + `"`, `"` + to + `"`, `"` + from + `/`, `"` + to + `/`}
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(d.Name()) != ".go" {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if changed := strings.NewReplacer(old...).Replace(string(data)); changed != string(data) {
			return os.WriteFile(p, []byte(changed), 0o644)
		}
		return nil
	})
}
