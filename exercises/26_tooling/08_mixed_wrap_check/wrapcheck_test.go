package mixedwrapcheck

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
)

const corpus = "testdata/corpus"

// unwrapped runs Unwrapped once per test binary: type-checking the corpus
// means type-checking net/http from source, which takes a while.
var unwrapped = sync.OnceValues(func() ([]string, error) { return Unwrapped(corpus) })

func TestUnwrapped(t *testing.T) {
	want := []string{
		"api.go:61",
		"config.go:44",
		"config.go:74",
		"orders.go:25",
		"payments.go:73",
		"payments.go:81",
		"store.go:82",
		"store.go:95",
	}
	got, err := unwrapped()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("missed %s: an error is formatted there without %%w. The argument's name does not matter, its type does", w)
		}
	}
	for _, g := range got {
		if !slices.Contains(want, g) {
			t.Errorf("reported %s, where no argument's type implements error or the error is wrapped. A variable named err can hold a string", g)
		}
	}
}

// The answer is stored as a hash so it is not in the repo in plain text.
const answerHash = "f97fb206523c1227d1b84e14d75de63f2a1b82bf3dd198fd8d24026e85ee98e9"

func TestAnswer(t *testing.T) {
	raw, err := os.ReadFile("ANSWER")
	if err != nil {
		t.Fatal("no ANSWER file yet: run Unwrapped on the corpus, decide which findings break something, and list them in ANSWER")
	}
	found, err := unwrapped()
	if err != nil {
		t.Fatal(err)
	}
	var picked []string
	for line := range strings.Lines(string(raw)) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !slices.Contains(found, line) {
			t.Errorf("ANSWER lists %q, which is not one of the findings %v", line, found)
		}
		picked = append(picked, line)
	}
	slices.Sort(picked)
	picked = slices.Compact(picked)
	sum := sha256.Sum256([]byte(strings.Join(picked, "\n")))
	if hex.EncodeToString(sum[:]) != answerHash {
		t.Errorf("ANSWER lists %d findings, and that is not the set that breaks something. For each finding, follow the error to its callers: it matters when some code in the corpus checks it with errors.Is or errors.AsType, and that check can no longer see the cause. An error that is only printed, logged, or hidden on purpose can stay as it is", len(picked))
	}
}
