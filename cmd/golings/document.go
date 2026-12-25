package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/smithlings/golings/internal/judgement"
	"github.com/smithlings/golings/internal/predict"
)

// Some exercises have no code to fix. The learner reads code, a diff or a
// ticket and answers in a file, which is what the runner checks:
//
//	TRIAGE.md  is each snippet fine, broken, or does it depend?
//	REVIEW.md  comments on the pull request in change.diff
//	FIRST.md   which check first, and what does it show?
//
// The answers are in solutions/<exercise>/KEY.md. The first answers count and
// are kept in state.

var docFiles = []string{"TRIAGE.md", "REVIEW.md", "FIRST.md"}

// docKind returns which judgement file dir has, or "".
func docKind(dir string) string {
	for _, f := range docFiles {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			return f
		}
	}
	return ""
}

// docResult is how far a learner has got in a judgement exercise.
type docResult struct {
	done   bool
	missed bool   // an answer was wrong, which a solution never may be
	status string // for list, such as "case 3 of 10"
	text   string
}

// checkDoc checks the answers in dir and locks the new ones. With peek it only
// looks: list and drill go through every exercise, and an answer they locked
// would never get its explanation read.
func checkDoc(dir, kind string, now time.Time, peek bool) docResult {
	doc := readText(filepath.Join(dir, kind))
	key := readText(filepath.Join("solutions", name(dir), "KEY.md"))
	rec := &recorder{dir: dir, now: now, on: learning(dir)}
	rec.peek = peek && rec.on
	var d docResult
	switch kind {
	case "TRIAGE.md":
		d = checkTriage(rec, doc, key)
	case "REVIEW.md":
		d = checkReview(rec, doc, key, readText(filepath.Join(dir, "change.diff")))
	default:
		d = checkFirst(rec, doc, key)
	}
	if rec.err != nil {
		d.text += fmt.Sprintf("\n\nWarning: could not save your progress in %s: %v", state, rec.err)
	}
	return d
}

func reportDoc(r result) {
	label := "TODO"
	if r.done() {
		label = "DONE"
	}
	fmt.Printf("%s  %s\n\n%s\n", label, name(r.dir), strings.TrimSpace(r.doc.text))
	if !r.done() {
		if line := hintLine(name(r.dir)); line != "" {
			fmt.Printf("\n%s\n", line)
		}
	}
}

func checkTriage(rec *recorder, doc, keyDoc string) docResult {
	cases, keys := judgement.ParseTriage(doc), judgement.ParseTriageKey(keyDoc)
	for n := 1; n <= len(keys); n++ {
		if !slices.ContainsFunc(cases, func(c judgement.Case) bool { return c.N == n }) {
			return docResult{status: fmt.Sprintf("case %d is missing", n), text: fmt.Sprintf("TRIAGE.md has no heading \"## %d. ...\" any more. Put it back, or undo your\nlast change. If it is there, look for a ``` line above it that is never closed.\n", n)}
		}
	}
	before := judgement.ParseAnswers(rec.load("triage"))
	locked := slices.Clone(before)
	if !rec.peek {
		locked = judgement.Lock(locked, cases)
	}
	if len(locked) > len(before) {
		rec.save("triage", judgement.FormatAnswers(locked))
	}

	var b strings.Builder
	right := 0
	var missed []string
	perCue := map[string][2]int{}
	for i, a := range locked {
		k := keys[a.N]
		ok := a.Verdict == k.Verdict
		tally := perCue[k.Cue]
		tally[1]++
		if ok {
			right++
			tally[0]++
		} else if !slices.Contains(missed, k.Cue) {
			missed = append(missed, k.Cue)
		}
		perCue[k.Cue] = tally
		if i >= len(before) {
			rec.cue(k.Cue, ok)
		}
		// Explain the answers locked just now. On a later run, explain the newest
		// one again, or every miss once all cases are answered.
		again := i == len(locked)-1
		if len(locked) == len(cases) {
			again = !ok
		}
		if i >= len(before) || again && len(locked) == len(before) {
			fmt.Fprintf(&b, "Case %d: %s\n%s\n%s\n\n", a.N, outcome(a, k), askFirst(a, k), indent(k.Text))
			continue
		}
		fmt.Fprintf(&b, "Case %d: %s\n", a.N, outcome(a, k))
	}

	for i, a := range locked {
		if i < len(before) && i < len(cases) && cases[i].Verdict != "" && cases[i].Verdict != a.Verdict {
			fmt.Fprintf(&b, "\nCase %d is locked: your first answer, %s, counts.\n", a.N, a.Verdict)
		}
	}

	d := docResult{missed: len(missed) > 0}
	if len(locked) < len(cases) {
		c := cases[len(locked)]
		d.status = fmt.Sprintf("case %d of %d", c.N, len(cases))
		fmt.Fprintf(&b, "\nNext, case %d of %d in TRIAGE.md: %s\n  %s.\n", c.N, len(cases), c.Title, c.Open())
		for _, later := range cases[len(locked)+1:] {
			if later.Open() == "" {
				fmt.Fprintf(&b, "\nYour answer to case %d is kept in the file. It counts when the cases before it are\nanswered.\n", later.N)
				break
			}
		}
		d.text = b.String()
		return d
	}
	fmt.Fprintf(&b, "\nYou got %d of %d right.\n", right, len(locked))
	for _, cue := range slices.Sorted(maps.Keys(perCue)) {
		fmt.Fprintf(&b, "  %-28s %d of %d\n", cue, perCue[cue][0], perCue[cue][1])
	}
	fmt.Fprintf(&b, "\nHow sure you were:\n")
	for _, line := range judgement.Calibration(locked, keys) {
		fmt.Fprintf(&b, "  %s\n", line)
	}
	if line := judgement.HastyCount(locked, keys); line != "" {
		fmt.Fprintf(&b, "\n%s\n", line)
	}
	d.finish(rec, &b, doc, missed)
	return d
}

// askFirst is the question to ask before saying broken, for a learner who said it
// about a case with a missing fact. It is "" for every other answer.
func askFirst(a judgement.Answer, k judgement.Key) string {
	if !judgement.Hasty(a, k) {
		return ""
	}
	return "\n  Which sentence above the code says that the failure will happen? If there is\n  none, ask what you would have to know. That missing fact is the answer.\n"
}

func outcome(a judgement.Answer, k judgement.Key) string {
	if a.Verdict == k.Verdict {
		return fmt.Sprintf("%s, right (you were %d%% sure)", a.Verdict, a.Sure)
	}
	return fmt.Sprintf("you said %s, the answer is %s (you were %d%% sure)", a.Verdict, k.Verdict, a.Sure)
}

func checkReview(rec *recorder, doc, keyDoc, diff string) docResult {
	key := judgement.ParseReviewKey(keyDoc)
	kept := rec.load("reviews")
	if kept == "" {
		comments, bad := judgement.ParseComments(doc)
		files, last := judgement.DiffFiles(diff), judgement.LastLines(diff)
		var open []string
		for _, line := range bad {
			open = append(open, fmt.Sprintf("this line is not \"file:line sentence\": %s", line))
		}
		for _, c := range comments {
			if !slices.Contains(files, c.File) {
				open = append(open, fmt.Sprintf("%s is not in change.diff, which has %s", c.File, strings.Join(files, ", ")))
			} else if n := last[c.File]; n > 0 && (c.Line < 1 || c.Line > n) { // a deleted file has no numbers
				open = append(open, fmt.Sprintf("%s has no line %d, its last one is %d", c.File, c.Line, n))
			}
		}
		if !slices.ContainsFunc(predict.ParseFenced(doc), predict.Section.Submitted) {
			open = append(open, "write yes under the last heading when your review is final")
		}
		if len(open) > 0 {
			return docResult{status: "review", text: "Read change.diff and write your comments in REVIEW.md. Still open:\n\n  - " + strings.Join(open, "\n  - ")}
		}
		if rec.peek {
			return docResult{status: "submitted, not run yet"}
		}
		kept = doc
		rec.save("reviews", doc)
	} else {
		rec.replay = true
	}

	comments, _ := judgement.ParseComments(kept)
	now, bad := judgement.ParseComments(doc)
	edited := !slices.Equal(comments, now) || len(bad) > 0
	score := judgement.Grade(comments, key)
	var b strings.Builder
	var missed []string
	problems, check, alarms := 0, 0, 0
	miss := func(cue string) {
		if !slices.Contains(missed, cue) {
			missed = append(missed, cue)
		}
	}
	for i, f := range key {
		hits := score.Hits[i]
		verdict := ""
		switch {
		case f.Kind == "problem":
			problems++
			// A shared line does not show which problem was meant, so it says
			// nothing about the cue, and drill still asks for it.
			if !judgement.Unsure(hits) {
				rec.cue(f.Cue, len(hits) > 0)
			}
			switch {
			case score.Found[i]:
				verdict = "a problem you found"
			case len(hits) > 0:
				verdict = "a problem to check yourself: does your comment name it?"
				check++
			default:
				verdict = "a problem you did not mention"
				miss(f.Cue)
			}
		case f.Kind == "fine" && len(hits) > 0:
			alarms++
			rec.cue(f.Cue, false)
			miss(f.Cue)
			verdict = "a false alarm: this is fine"
		case f.Kind == "fine":
			verdict = "looks odd and is fine, and you left it alone"
		case f.Kind == "extra" && len(hits) > 0:
			verdict = "a good find beyond the planted problems"
		case f.Kind == "extra":
			verdict = "worth knowing"
		case len(hits) > 0:
			verdict = "true, but not worth a comment"
		default:
			verdict = "a matter of style you rightly left out"
		}
		fmt.Fprintf(&b, "%s: %s\n", f.Covers(), verdict)
		for _, c := range hits {
			fmt.Fprintf(&b, "    you wrote: %s:%d %s\n", c.File, c.Line, c.Text)
			if note := c.Shared(); note != "" {
				fmt.Fprintf(&b, "    %s\n", note)
			}
		}
		fmt.Fprintf(&b, "\n%s\n\n", indent(f.Text))
	}
	for _, c := range score.Unlisted {
		fmt.Fprintf(&b, "%s:%d: the author planted nothing here. Check it again: it may be a real find.\n    you wrote: %s\n", c.File, c.Line, c.Text)
	}
	found, toCheck := len(score.Found), ""
	if check > 0 {
		toCheck = fmt.Sprintf(", %d to check", check)
	}
	fmt.Fprintf(&b, "\nYou found %d of %d problems%s, with %d false %s.\n", found, problems, toCheck, alarms, plural(alarms, "alarm"))
	b.WriteString("The runner matches lines, not sentences. Compare what you wrote with each\nexplanation: the right line for the wrong reason is still a miss.\n")
	if check > 0 {
		b.WriteString("To check: a comment on a line of several problems counts for one of them. If yours\nnames more of them, count those as found too. One that it does not name is still a\nmiss.\n")
	}
	if alarms > 0 && found+check < problems {
		b.WriteString("If a false alarm was meant for a problem listed as not mentioned, count it as\nfound.\n")
	}
	if edited {
		b.WriteString("You changed your comments since. The ones you submitted first count.\n")
	}
	d := docResult{missed: len(missed) > 0}
	d.finish(rec, &b, doc, missed)
	return d
}

func checkFirst(rec *recorder, doc, keyDoc string) docResult {
	key, diag := judgement.ParseFirstKey(keyDoc), judgement.ParseFirst(doc)
	kept := judgement.ParseFirst(rec.load("first"))

	// Moves locked before stay as they were. Once the cause is found, another
	// move would only change the count.
	moves := kept.Moves
	open := diag.Moves[min(len(moves), len(diag.Moves)):]
	if kept.Solved != "" || rec.peek {
		open, diag.Cause = nil, kept.Solved
	}
	bad := ""
	for _, m := range open {
		_, known := key.Check(m.Check)
		used := slices.ContainsFunc(moves, func(old judgement.Move) bool { return old.Check == m.Check })
		if m.Expect == "" || !known || used {
			switch {
			case m.Check != "" && !known:
				bad = fmt.Sprintf("%q is not one of the checks.", m.Check)
			case used:
				bad = fmt.Sprintf("You already ran check %s. Its result is above.", m.Check)
			case m.Check != "":
				bad = "Say what you expect the check to show before you run it."
			}
			break
		}
		moves = append(moves, m)
	}

	var b strings.Builder
	for i, m := range moves {
		c, _ := key.Check(m.Check)
		fmt.Fprintf(&b, "Move %d: check %s (%s)\n    you expected: %s\n\n%s\n\n", i+1, c.Letter, c.Cost, m.Expect, indent(c.Text))
	}
	firstCause := kept.Cause
	cause, known := key.Cause(diag.Cause)
	// A cause written before any result was on the screen is a guess, so it does
	// not count yet. A solution is read in one go.
	early := known && len(kept.Moves) == 0 && (rec.on || len(moves) == 0)
	if early {
		known = false
	}
	if known && firstCause == "" {
		firstCause = cause.Number
		rec.cue(key.Cue, cause.Right)
	}
	solved := kept.Solved
	if known && cause.Right {
		solved = cause.Number
	}
	if len(moves) > len(kept.Moves) || firstCause != kept.Cause || solved != kept.Solved {
		rec.save("first", formatDiagnosis(moves, firstCause, solved))
	}

	d := docResult{status: fmt.Sprintf("move %d", len(moves)+1)}
	if !known || !cause.Right {
		if known {
			fmt.Fprintf(&b, "Cause %s is not the one:\n\n%s\n\n", cause.Number, indent(cause.Text))
		}
		if bad != "" {
			fmt.Fprintf(&b, "%s\n", bad)
		}
		for i, m := range kept.Moves {
			if i < len(diag.Moves) && diag.Moves[i] != m {
				fmt.Fprintf(&b, "Move %d is locked: what you wrote first counts.\n", i+1)
			}
		}
		if !known && !early && diag.Cause != "" {
			fmt.Fprintf(&b, "%q is not the number of a cause.\n", diag.Cause)
		}
		if early && len(moves) == 0 {
			b.WriteString("A cause counts only after you have seen the result of a check.\n")
		}
		if early && len(moves) > 0 {
			b.WriteString("You named a cause before you saw a result, so it does not count yet. Read the\nresult, change the cause if you like, and run this again.\n")
		} else if len(moves) == 0 && len(diag.Moves) > 0 {
			b.WriteString("Read FIRST.md. Under Move 1, write what you expect to see, then the letter\nof one check. The runner prints what that check returns.\n")
		} else if len(moves) == len(key.Checks) {
			b.WriteString("You have run every check. Name the cause.\n")
		} else if len(diag.Moves) <= len(moves) {
			fmt.Fprintf(&b, "FIRST.md has no heading \"## Move %d\" any more. Put it back with its Expect: and Check:\nlines, or name the cause.\n", len(diag.Moves)+1)
		} else {
			b.WriteString("Take another move in FIRST.md, or name the cause once you are sure.\n")
		}
		d.text = b.String()
		return d
	}

	fmt.Fprintf(&b, "Cause %s is right:\n\n%s\n\n", cause.Number, indent(cause.Text))
	if firstCause != cause.Number {
		fmt.Fprintf(&b, "Your first answer was cause %s, and that is the one that counts.\n\n", firstCause)
	}
	fmt.Fprintf(&b, "You used %d %s. The reference takes %d: %s.\n\n%s\n\n", len(moves), plural(len(moves), "move"), len(key.Moves), strings.Join(key.Moves, ", then "), indent(key.Why))
	for _, letter := range key.Moves {
		if !slices.ContainsFunc(moves, func(m judgement.Move) bool { return m.Check == letter }) {
			fmt.Fprintf(&b, "The reference also runs check %s. Did your checks rule out every other cause?\n\n", letter)
			break
		}
	}

	for _, c := range key.Checks {
		if !slices.ContainsFunc(moves, func(m judgement.Move) bool { return m.Check == c.Letter }) {
			fmt.Fprintf(&b, "Check %s (%s), which you did not run, would have shown:\n\n%s\n\n", c.Letter, c.Cost, indent(c.Text))
		}
	}
	var missed []string
	if first, _ := key.Cause(firstCause); !first.Right {
		missed = append(missed, key.Cue)
	}
	d.missed = len(missed) > 0
	d.finish(rec, &b, doc, missed)
	return d
}

// formatDiagnosis writes locked moves in the FIRST.md shape.
func formatDiagnosis(moves []judgement.Move, cause, solved string) string {
	var b strings.Builder
	for i, m := range moves {
		fmt.Fprintf(&b, "## Move %d\nExpect: %s\nCheck: %s\n\n", i+1, m.Expect, m.Check)
	}
	fmt.Fprintf(&b, "## Cause\nCause: %s\n\n## Solved\nCause: %s\n", cause, solved)
	return b.String()
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// finish ends a judgement exercise: at once without a miss, and otherwise
// when every missed cue has a line in the learner's own words. drill shows
// those lines again. A line accepted once stays accepted, so tidying the file
// does not reopen the exercise.
func (d *docResult) finish(rec *recorder, b *strings.Builder, doc string, missed []string) {
	lines, half := judgement.CueLines(doc)
	kept, _ := judgement.CueLines(rec.load("lessons"))
	var open []string
	saved := "## " + judgement.NextTime + "\n"
	for _, cue := range missed {
		switch {
		case lines[cue] != "":
			rec.line(cue, lines[cue])
			kept[cue] = lines[cue]
		case kept[cue] == "":
			open = append(open, cue)
			continue
		}
		saved += cue + ": " + kept[cue] + "\n"
	}
	if len(missed) > len(open) {
		rec.save("lessons", saved)
	}
	d.done = len(open) == 0
	if !d.done {
		d.status = "write your cue lines"
		fmt.Fprintf(b, "\nOne thing left. Under \"## %s\", write a line for each of these cues, in\nyour own words. drill shows them to you again:\n\n", judgement.NextTime)
		for _, cue := range open {
			fmt.Fprintf(b, "  %s: Next time I see ..., I check ...\n", cue)
			if half[cue] {
				b.WriteString("    (your line for this cue needs \"Next time I see\", the warning sign, and what you do then, as in \"I check\" or \"I try\")\n")
			}
		}
	}
	d.text = b.String()
	if err := rec.flush(); err != nil {
		rec.err = errors.Join(rec.err, err)
	}
}

// recorder loads and saves one exercise's answers, and collects what they
// say about each cue. It does nothing for solutions.
type recorder struct {
	dir    string
	now    time.Time
	on     bool
	peek   bool // load, but never save
	replay bool // these answers were counted before
	cues   map[string]judgement.Progress
	err    error
}

func (r *recorder) path(kind string) string {
	return filepath.Join(state, kind, name(r.dir)+".md")
}

func (r *recorder) load(kind string) string {
	if !r.on {
		return ""
	}
	return readText(r.path(kind))
}

func (r *recorder) save(kind, text string) {
	if r.on && !r.peek {
		r.err = errors.Join(r.err, writeState(r.path(kind), []byte(text)))
	}
}

func (r *recorder) cue(id string, caught bool) {
	if r.on && !r.replay && !r.peek {
		r.open()
		r.cues[id] = r.cues[id].Record(caught, r.now)
		r.err = errors.Join(r.err, r.flush())
	}
}

func (r *recorder) line(id, text string) {
	if r.on && !r.peek {
		r.open()
		p := r.cues[id]
		p.Line = text
		r.cues[id] = p
	}
}

func (r *recorder) open() {
	if r.cues == nil {
		r.cues = loadCues()
	}
}

func (r *recorder) flush() error {
	if r.cues == nil {
		return nil
	}
	return saveJSON("cues.json", r.cues)
}

func loadCues() map[string]judgement.Progress {
	cues := map[string]judgement.Progress{}
	loadJSON("cues.json", &cues)
	return cues
}

// loadJSON leaves v as it is when the file is missing or unreadable: lost
// progress must never stop an exercise.
func loadJSON(file string, v any) {
	path := filepath.Join(state, file)
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if err := json.Unmarshal(data, v); err != nil && os.Rename(path, path+".damaged") == nil {
		fmt.Fprintf(os.Stderr, "golings: %s was damaged. It is now %s.damaged, and this part of your progress starts again.\n", path, path)
	}
}

func saveJSON(file string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeState(filepath.Join(state, file), append(data, '\n'))
}

func writeState(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// In one step, so that a runner in another terminal never reads half a file.
	next, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(next.Name())
	_, err = next.Write(data)
	if err := errors.Join(err, next.Chmod(0o644), next.Close()); err != nil {
		return err
	}
	if os.Rename(next.Name(), path) != nil {
		// Windows refuses while another program has the file open.
		return os.WriteFile(path, data, 0o644)
	}
	return nil
}

func readText(path string) string {
	data, _ := os.ReadFile(path)
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// docBlank reports whether a judgement file holds no answers.
func docBlank(dir string) bool {
	doc := readText(filepath.Join(dir, docKind(dir)))
	return trimmed(doc) == judgement.Blank(doc)
}

// trimmed is doc without indentation and blank lines, as Blank returns it.
func trimmed(doc string) string {
	var out []string
	for line := range strings.Lines(doc) {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}
