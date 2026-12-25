package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/smithlings/golings/internal/predict"
)

// Hints live in solutions/<exercise>/HINTS.md, one "## " section per hint,
// from a nudge towards the right place to something close to the fix. The
// runner shows one more each time it is asked, and remembers how many it
// has shown in .golings/hints/<exercise>.

// hints returns the hints for an exercise, in order.
func hints(exercise string) []predict.Section {
	data, err := os.ReadFile(filepath.Join("solutions", exercise, "HINTS.md"))
	if err != nil {
		return nil
	}
	return predict.Parse(string(data))
}

func hintsShown(exercise string) int {
	data, err := os.ReadFile(filepath.Join(state, "hints", exercise))
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return n
}

// hint prints every hint shown so far plus the next one.
func hint(exercise string) error {
	exercise = strings.Trim(filepath.ToSlash(exercise), "/")
	if _, err := os.Stat(filepath.Join("exercises", exercise)); err != nil {
		return err
	}
	all := hints(exercise)
	if len(all) == 0 {
		return fmt.Errorf("%s has no hints", exercise)
	}
	n := min(hintsShown(exercise)+1, len(all))
	path := filepath.Join(state, "hints", exercise)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(n)+"\n"), 0o644); err != nil {
		return err
	}
	for i, h := range all[:n] {
		fmt.Printf("Hint %d of %d: %s\n%s\n\n", i+1, len(all), h.Question, indent(h.Answer))
	}
	if n < len(all) {
		fmt.Println("Still stuck? Run the same command for the next hint.")
	} else {
		fmt.Printf("That was the last hint. The reference answer is in %s.\n", inRepo(filepath.Join("solutions", exercise)))
	}
	return nil
}

// hintLine is the line a failing report ends with, or "" when the exercise
// has no hints.
func hintLine(exercise string) string {
	all := hints(exercise)
	if len(all) == 0 {
		return ""
	}
	shown := hintsShown(exercise)
	if shown >= len(all) {
		return ""
	}
	return fmt.Sprintf("Stuck? go run ./cmd/golings hint %s (%d of %d shown)", label(filepath.Join("exercises", exercise)), shown, len(all))
}
