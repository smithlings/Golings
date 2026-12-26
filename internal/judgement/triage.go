// Package judgement reads the files of the exercises that check judgement
// instead of code: TRIAGE.md (is this snippet fine?), REVIEW.md (what is wrong
// with this diff?) and FIRST.md (what would you check first?), together with
// the KEY.md kept with each solution. It also schedules the cues for drill.
//
// Nothing here touches the disk. The runner loads and saves.
package judgement

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/smithlings/golings/internal/predict"
)

// NextTime is the section where a learner writes what to look for after a
// miss, one "cue: Next time I see ..., I check ..." line per missed cue.
const NextTime = "Next time"

// Verdicts are the answers a triage case accepts.
var Verdicts = []string{"fine", "broken", "depends"}

// Case is one snippet of a TRIAGE.md and the learner's answer to it.
type Case struct {
	N       int
	Title   string
	Prompt  string   // everything above the answer fields
	Code    []string // the fenced blocks, except those marked text
	Verdict string   // lower case, as written
	Why     string
	Sure    string // as written, such as "80%"
}

var (
	caseHeading = regexp.MustCompile(`^(\d+)\. (.+)$`)
	percent     = regexp.MustCompile(`^(\d+)\s*%\s*\.?$`)
)

// ParseTriage returns the numbered cases in doc, in file order.
func ParseTriage(doc string) []Case {
	var cases []Case
	for _, s := range predict.ParseFenced(doc) {
		m := caseHeading.FindStringSubmatch(s.Question)
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		prompt, fields := splitFields(s.Answer, "Verdict", "Why", "Sure")
		cases = append(cases, Case{
			N: n, Title: m[2], Prompt: prompt, Code: fences(prompt),
			Verdict: strings.ToLower(strings.Trim(fields["Verdict"], " .*`")),
			Why:     fields["Why"],
			Sure:    fields["Sure"],
		})
	}
	return cases
}

// Percent is how sure the learner is, or 0 while Sure is not a valid answer.
func (c Case) Percent() int {
	m := percent.FindStringSubmatch(c.Sure)
	if m == nil {
		return 0
	}
	if n, _ := strconv.Atoi(m[1]); n >= 50 && n <= 100 {
		return n
	}
	return 0
}

// Open returns what is still missing before the answer is locked, or "" when
// it is complete. The percent sign completes it, so an editor that saves as
// you type cannot lock in half an answer.
func (c Case) Open() string {
	switch {
	case c.Verdict == "":
		return "write fine, broken or depends after Verdict:"
	case !slices.Contains(Verdicts, c.Verdict):
		return fmt.Sprintf("the verdict %q is not fine, broken or depends", c.Verdict)
	case c.Why == "":
		return "say why in a few words after Why:"
	case low.MatchString(c.Sure):
		return "Sure: starts at 50%, a coin toss. If you are less sure than that, another verdict fits better"
	case c.Percent() == 0:
		return "say how sure you are after Sure:, from 50% to 100%. The % sign locks your answer"
	}
	return ""
}

// low is a confidence below 50%.
var low = regexp.MustCompile(`^\s*[0-4]?\d\s*%`)

// Key is the author's answer to one case.
type Key struct {
	Verdict string
	Cue     string
	Text    string
}

// ParseTriageKey reads the "## N" sections of a KEY.md.
func ParseTriageKey(doc string) map[int]Key {
	keys := map[int]Key{}
	for _, s := range predict.ParseFenced(doc) {
		n, err := strconv.Atoi(s.Question)
		if err != nil {
			continue
		}
		meta, text := splitMeta(s.Answer)
		keys[n] = Key{Verdict: meta["verdict"], Cue: meta["cue"], Text: text}
	}
	return keys
}

// Answer is a locked answer to a triage case.
type Answer struct {
	N       int
	Verdict string
	Why     string
	Sure    int
}

// FormatAnswers and ParseAnswers store locked answers in the KEY.md shape.
func FormatAnswers(answers []Answer) string {
	var b strings.Builder
	for _, a := range answers {
		fmt.Fprintf(&b, "## %d\nverdict: %s\nsure: %d\n%s\n\n", a.N, a.Verdict, a.Sure, a.Why)
	}
	return b.String()
}

func ParseAnswers(doc string) []Answer {
	var out []Answer
	for _, s := range predict.ParseFenced(doc) {
		n, err := strconv.Atoi(s.Question)
		if err != nil {
			continue
		}
		meta, why := splitMeta(s.Answer)
		sure, _ := strconv.Atoi(meta["sure"])
		out = append(out, Answer{N: n, Verdict: meta["verdict"], Why: why, Sure: sure})
	}
	return out
}

// Lock adds every newly completed case to the answers locked before, in
// order, stopping at the first open one. Answers already locked never change.
func Lock(locked []Answer, cases []Case) []Answer {
	for _, c := range cases[min(len(locked), len(cases)):] {
		if c.Open() != "" {
			break
		}
		locked = append(locked, Answer{N: c.N, Verdict: c.Verdict, Why: c.Why, Sure: c.Percent()})
	}
	return locked
}

// Calibration compares confidence with results, one line per band used.
func Calibration(answers []Answer, keys map[int]Key) []string {
	bands := []struct{ lo, hi int }{{50, 69}, {70, 89}, {90, 100}}
	var out []string
	for _, b := range bands {
		right, all := 0, 0
		for _, a := range answers {
			if a.Sure < b.lo || a.Sure > b.hi {
				continue
			}
			all++
			if a.Verdict == keys[a.N].Verdict {
				right++
			}
		}
		if all > 0 {
			out = append(out, fmt.Sprintf("when you said %d to %d%% you were right %d of %d", b.lo, b.hi, right, all))
		}
	}
	return out
}

// Hasty reports whether a learner called a case broken that only a missing fact
// can decide.
func Hasty(a Answer, k Key) bool { return a.Verdict == "broken" && k.Verdict == "depends" }

// HastyCount says how many of the cases with a missing fact were called broken,
// or "" when none was. The counts per cue do not show this habit.
func HastyCount(answers []Answer, keys map[int]Key) string {
	hasty, all := 0, 0
	for _, a := range answers {
		if keys[a.N].Verdict != "depends" {
			continue
		}
		all++
		if Hasty(a, keys[a.N]) {
			hasty++
		}
	}
	if hasty == 0 {
		return ""
	}
	return fmt.Sprintf("You said broken where the answer is depends: %d of %d.", hasty, all)
}

// lesson asks for a warning sign and for something to do: "I check", "I try", "I will ask".
var lesson = regexp.MustCompile(`(?i)^next time i see\s+\S.*\W(i|i'll|i’ll)\s+\w+\s+\S`)

// CueLines reads the Next time section: the learner's line per cue. Half a
// line, or the template with its dots, is not a lesson yet: those cues are
// returned in half.
func CueLines(doc string) (lines map[string]string, half map[string]bool) {
	lines, half = map[string]string{}, map[string]bool{}
	for _, s := range predict.ParseFenced(doc) {
		if s.Question != NextTime {
			continue
		}
		for line := range strings.Lines(s.Answer) {
			line = strings.TrimLeft(strings.TrimSpace(line), "-*` ")
			cue, text, ok := strings.Cut(line, ":")
			cue = strings.Trim(cue, "` ")
			text = strings.TrimSpace(text)
			template := strings.Contains(strings.ToLower(text), "i see ..., i check ...")
			if ok && lesson.MatchString(text) && !template {
				lines[cue] = text
			} else {
				half[cue] = true
			}
		}
	}
	return lines, half
}

// splitFields separates the text above the first "Name:" line from the
// fields. Lines inside a code fence are never fields. A field runs until the
// next one, so an answer may take several lines.
func splitFields(body string, names ...string) (string, map[string]string) {
	fields := map[string]string{}
	var prompt []string
	current, fenced := "", false
	for line := range strings.Lines(body) {
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}
		label, rest, ok := strings.Cut(line, ":")
		i := slices.IndexFunc(names, func(n string) bool { return strings.EqualFold(n, strings.TrimSpace(label)) })
		if ok && !fenced && i >= 0 {
			current = names[i]
			fields[current] = strings.TrimSpace(rest)
			continue
		}
		if current == "" {
			prompt = append(prompt, line)
			continue
		}
		fields[current] = strings.TrimSpace(fields[current] + "\n" + line)
	}
	return predict.Block(strings.Join(prompt, "\n")), fields
}

var metaLine = regexp.MustCompile(`^([a-z]+): *(.*)$`)

// splitMeta reads the "name: value" lines at the top of a key section and
// returns them with the text below.
func splitMeta(body string) (map[string]string, string) {
	meta := map[string]string{}
	lines := strings.Split(body, "\n")
	i := 0
	for ; i < len(lines); i++ {
		m := metaLine.FindStringSubmatch(lines[i])
		if m == nil || !slices.Contains([]string{"verdict", "cue", "sure", "kind", "also", "cost", "moves"}, m[1]) {
			break
		}
		meta[m[1]] = strings.TrimSpace(m[2])
	}
	return meta, predict.Block(strings.Join(lines[i:], "\n"))
}

// fences returns the fenced code blocks in text. A block marked text is a log
// or program output, not code, and is left out.
func fences(text string) []string {
	var blocks []string
	var block []string
	open, skip := false, false
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		if lang, ok := strings.CutPrefix(strings.TrimSpace(line), "```"); ok {
			if open && !skip {
				blocks = append(blocks, strings.Join(block, "\n"))
			}
			open, skip, block = !open, lang == "text", nil
			continue
		}
		if open {
			block = append(block, line)
		}
	}
	return blocks
}

// Contains reports whether every line of snippet appears in source, together
// and in order. Indentation and blank lines do not count.
func Contains(source, snippet string) bool {
	want, have := codeLines(snippet), codeLines(source)
	if len(want) == 0 {
		return false
	}
	for i := 0; i+len(want) <= len(have); i++ {
		if slices.Equal(have[i:i+len(want)], want) {
			return true
		}
	}
	return false
}

func codeLines(s string) []string {
	var out []string
	for line := range strings.Lines(s) {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// CodeLen counts the lines of a snippet, blank ones left out.
func CodeLen(snippet string) int { return len(codeLines(snippet)) }

// Blank removes every answer from a judgement file, which is how the copy in
// exercises/ has to look.
func Blank(doc string) string {
	var out []string
	fenced, dropping := false, false
	for line := range strings.Lines(doc) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
		}
		if q, ok := strings.CutPrefix(line, "## "); ok && !fenced {
			out = append(out, line)
			dropping = slices.Contains([]string{NextTime, YourComments, predict.Submit}, q)
			continue
		}
		if name, _, ok := strings.Cut(line, ":"); ok && !fenced &&
			slices.Contains([]string{"Verdict", "Why", "Sure", "Expect", "Check", "Cause"}, name) {
			out = append(out, name+":")
			dropping = true
			continue
		}
		if !dropping && line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}
