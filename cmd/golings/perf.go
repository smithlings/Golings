package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// bench is one line of `go test -bench -benchmem` output.
type bench struct {
	ns, bytes, allocs float64
}

// hasBenchmark reports whether a test file in dir declares a benchmark. Only
// those exercises get a performance report: on most exercises a benchmark
// would measure noise.
func hasBenchmark(dir string) bool {
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	for _, f := range files {
		if data, err := os.ReadFile(f); err == nil && strings.Contains(string(data), "\nfunc Benchmark") {
			return true
		}
	}
	return false
}

// parseBench reads benchmark results from go test output, keyed by name
// without the -GOMAXPROCS suffix.
func parseBench(out string) map[string]bench {
	res := make(map[string]bench)
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) < 4 || !strings.HasPrefix(f[0], "Benchmark") {
			continue
		}
		name := f[0]
		if i := strings.LastIndexByte(name, '-'); i > 0 {
			if _, err := strconv.Atoi(name[i+1:]); err == nil {
				name = name[:i]
			}
		}
		var b bench
		ok := false
		for i := 2; i+1 < len(f); i++ {
			v, err := strconv.ParseFloat(f[i], 64)
			if err != nil {
				continue
			}
			switch f[i+1] {
			case "ns/op":
				b.ns, ok = v, true
			case "B/op":
				b.bytes = v
			case "allocs/op":
				b.allocs = v
			}
		}
		if ok {
			res[name] = b
		}
	}
	return res
}

// band describes mine against ref in coarse steps, because benchmark runs on
// a laptop vary by tens of percent and finer numbers would mislead.
func band(mine, ref float64) string {
	switch {
	case mine == ref:
		return "the same"
	case ref == 0:
		return "more (the reference uses none)"
	case mine == 0:
		return "less (you use none)"
	}
	r := mine / ref
	switch {
	case r < 1.5 && r > 1/1.5:
		return "about the same"
	case r >= 1:
		return fmt.Sprintf("about %sx more", roundRatio(r))
	default:
		return fmt.Sprintf("about %sx less", roundRatio(1/r))
	}
}

func roundRatio(r float64) string {
	if r < 10 {
		return strconv.FormatFloat(math.Round(r*2)/2, 'f', -1, 64)
	}
	return strconv.Itoa(int(math.Round(r)))
}

// measure runs the benchmarks of dir at stage n twice: on the learner's code
// and, through a go build overlay, on the reference copy for that stage. Both
// run back to back on the same machine, so the comparison is fair even when
// the absolute numbers are not. It returns lines ready to print, or nil.
func measure(ctx context.Context, dir string, n int) []string {
	refDir := filepath.Join("solutions", name(dir), "testdata", "reference", "stage"+strconv.Itoa(n))
	if !hasBenchmark(dir) {
		return nil
	}
	ref := readSources(refDir)
	if len(ref) == 0 {
		return nil
	}
	args := []string{"test", "-run", "^$", "-bench", ".", "-benchmem", "-count", "1"}
	if n > 1 {
		var tags []string
		for i := 2; i <= n; i++ {
			tags = append(tags, "stage"+strconv.Itoa(i))
		}
		args = append(args, "-tags", strings.Join(tags, ","))
	}
	pkg := "./" + filepath.ToSlash(dir)
	out, err := exec.CommandContext(ctx, "go", append(args, pkg)...).CombinedOutput()
	if err != nil {
		return nil
	}
	mine := parseBench(string(out))

	// The overlay hides the learner's files and puts the reference's in place.
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil
	}
	replace := make(map[string]string)
	for file := range readSources(dir) {
		replace[filepath.Join(abs, file)] = ""
	}
	for file := range ref {
		src, err := filepath.Abs(filepath.Join(refDir, file))
		if err != nil {
			return nil
		}
		replace[filepath.Join(abs, file)] = src
	}
	overlay, err := os.CreateTemp("", "golings-overlay-*.json")
	if err != nil {
		return nil
	}
	defer os.Remove(overlay.Name())
	if err := json.NewEncoder(overlay).Encode(map[string]any{"Replace": replace}); err != nil {
		overlay.Close()
		return nil
	}
	overlay.Close()
	out, err = exec.CommandContext(ctx, "go", append(append(args, "-overlay", overlay.Name()), pkg)...).CombinedOutput()
	if err != nil {
		return nil
	}
	theirs := parseBench(string(out))

	var lines []string
	for _, b := range slices.Sorted(maps.Keys(mine)) {
		r, ok := theirs[b]
		if !ok {
			continue
		}
		m := mine[b]
		lines = append(lines, fmt.Sprintf("stage %d, %s, against the reference: time %s, memory %s, allocations %s",
			n, b, band(m.ns, r.ns), band(m.bytes, r.bytes), band(m.allocs, r.allocs)))
	}
	return lines
}
