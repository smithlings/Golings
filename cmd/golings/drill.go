package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/smithlings/golings/internal/judgement"
)

// drillSize is how many cases one drill asks: a few minutes, so that doing
// one every day is easy.
const drillSize = 5

// drill asks a few triage cases without saying what they are about. The
// cues that were missed come back first (see judgement.Pick).
func drill(in io.Reader, out io.Writer, now time.Time) error {
	pool, err := drillPool(now)
	if err != nil {
		return err
	}
	if len(pool) == 0 {
		fmt.Fprintln(out, "Nothing to drill yet. Not every chapter brings cases for the drill. The first ones")
		fmt.Fprintf(out, "come when you have finished the triage exercise %s.\n", firstTriage())
		return nil
	}
	cues, shown := loadCues(), map[string]string{}
	loadJSON("drill.json", &shown)
	items := judgement.Pick(pool, cues, shown, now, drillSize, func(s []judgement.Item) {
		rand.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
	})

	if len(items) == 0 {
		fmt.Fprintln(out, "You have answered every case you can get today. Come back tomorrow, or finish more exercises.")
		return nil
	}
	fmt.Fprintf(out, "%d short %s. Is each one fine, broken, or does it depend on a fact you are not given?\n", len(items), plural(len(items), "case"))
	lines := bufio.NewScanner(in)
	right := 0
	var answers []judgement.Answer
	keys := map[int]judgement.Key{}
	var missed []string
	for i, it := range items {
		fmt.Fprintf(out, "\n%d of %d  %s\n\n%s\n\n", i+1, len(items), it.Case.Title, it.Case.Prompt)
		verdict, ok := ask(lines, out, "fine, broken or depends? ", "Type one of the three words, or its first letter.", func(s string) (string, bool) {
			for _, v := range judgement.Verdicts {
				if s != "" && strings.HasPrefix(v, strings.ToLower(s)) {
					return v, true
				}
			}
			return "", false
		})
		if !ok {
			break
		}
		why := "why? "
		if verdict == "depends" {
			why = "which one fact decides it? "
		}
		reason, ok := ask(lines, out, why, "A few words are enough. You compare them with the explanation.", func(s string) (string, bool) { return s, s != "" })
		if !ok {
			break
		}
		sure, ok := ask(lines, out, "how sure, 50 to 100? ", "Type a number from 50 (a coin toss) to 100 (certain).", func(s string) (string, bool) {
			s = strings.TrimSuffix(s, "%")
			n, err := strconv.Atoi(strings.TrimSpace(s))
			return s, err == nil && n >= 50 && n <= 100
		})
		if !ok {
			break
		}
		n, _ := strconv.Atoi(strings.TrimSpace(sure))
		caught := verdict == it.Key.Verdict
		if caught {
			right++
		} else if !slices.Contains(missed, it.Cue) {
			missed = append(missed, it.Cue)
		}
		answer := judgement.Answer{N: i, Verdict: verdict, Why: reason, Sure: n}
		fmt.Fprintf(out, "\n%s\n    you said: %s\n%s\n%s\n", outcome(answer, it.Key), reason, askFirst(answer, it.Key), indent(it.Key.Text))
		cues[it.Cue] = cues[it.Cue].Record(caught, now)
		shown[it.ID] = now.Format(time.DateOnly)
		if err := errors.Join(saveJSON("cues.json", cues), saveJSON("drill.json", shown)); err != nil {
			return err
		}
		answers, keys[i] = append(answers, answer), it.Key
	}
	if len(answers) == 0 {
		fmt.Fprintln(out, "No case answered, so nothing was counted.")
		return lines.Err()
	}
	fmt.Fprintln(out, "\nHow sure you were:")
	for _, line := range judgement.Calibration(answers, keys) {
		fmt.Fprintf(out, "  %s\n", line)
	}
	if line := judgement.HastyCount(answers, keys); line != "" {
		fmt.Fprintf(out, "\n%s\n", line)
	}
	if len(missed) > 0 {
		fmt.Fprintln(out, "\nThe cues of the cases you got wrong, in your own words where you wrote them down:")
		for _, cue := range missed {
			line := cues[cue].Line
			if line == "" {
				line = "You have not written a note for this cue yet. guides/instincts.md has its row."
			}
			fmt.Fprintf(out, "  %s: %s\n", cue, line)
		}
	}
	fmt.Fprintf(out, "\nYou got %d of %d right.\n", right, len(answers))
	return lines.Err()
}

// ask repeats a question until the answer is valid. It reports false when
// the input ends.
func ask(in *bufio.Scanner, out io.Writer, question, help string, valid func(string) (string, bool)) (string, bool) {
	for {
		fmt.Fprint(out, question)
		if !in.Scan() {
			fmt.Fprintln(out)
			return "", false
		}
		if answer, ok := valid(strings.TrimSpace(in.Text())); ok {
			return answer, true
		}
		fmt.Fprintln(out, help)
	}
}

// drillPool returns the cases of every finished triage exercise, and the
// drills/ cases of every finished chapter.
func drillPool(now time.Time) ([]judgement.Item, error) {
	dirs, err := exercises("exercises")
	if err != nil {
		return nil, err
	}
	var pool []judgement.Item
	unfinished, chapters := map[string]bool{}, []string{}
	for _, dir := range dirs {
		chapter, _, _ := strings.Cut(name(dir), "/")
		if !slices.Contains(chapters, chapter) {
			chapters = append(chapters, chapter)
		}
		kind := docKind(dir)
		switch {
		case kind == "" && hasMarker(dir), kind != "" && !checkDoc(dir, kind, now, true).done:
			unfinished[chapter] = true
		case kind == "TRIAGE.md":
			pool = append(pool, items(dir, filepath.Join("solutions", name(dir)), false)...)
		}
	}
	for _, chapter := range chapters {
		if dir := filepath.Join("drills", chapter); !unfinished[chapter] {
			pool = append(pool, items(dir, dir, true)...)
		}
	}
	return pool, nil
}

func items(dir, keyDir string, bank bool) []judgement.Item {
	keys := judgement.ParseTriageKey(readText(filepath.Join(keyDir, "KEY.md")))
	var out []judgement.Item
	for _, c := range judgement.ParseTriage(readText(filepath.Join(dir, "TRIAGE.md"))) {
		k := keys[c.N]
		out = append(out, judgement.Item{ID: fmt.Sprintf("%s#%d", filepath.ToSlash(dir), c.N), Cue: k.Cue, Bank: bank, Case: c, Key: k})
	}
	return out
}

func firstTriage() string {
	dirs, _ := exercises("exercises")
	for _, dir := range dirs {
		if _, err := os.Stat(filepath.Join(dir, "TRIAGE.md")); err == nil {
			return name(dir)
		}
	}
	return "there is none yet"
}
