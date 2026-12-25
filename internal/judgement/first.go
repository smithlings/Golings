package judgement

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/smithlings/golings/internal/predict"
)

// Move is one check a learner chose and what they expected it to show.
type Move struct {
	Expect string
	Check  string // one lower-case letter once it is valid
}

// Diagnosis is the learner's side of a FIRST.md.
type Diagnosis struct {
	Moves  []Move // Move 1, Move 2, ... up to the first missing heading
	Cause  string
	Solved string // the right cause; only in saved answers
}

// ParseFirst reads the moves and the cause. An unfinished move has an empty
// Expect or Check.
func ParseFirst(doc string) Diagnosis {
	var d Diagnosis
	moves := map[string]Move{}
	for _, s := range predict.ParseFenced(doc) {
		switch {
		case strings.HasPrefix(s.Question, "Move "):
			_, f := splitFields(s.Answer, "Expect", "Check")
			if _, twice := moves[s.Question]; !twice {
				moves[s.Question] = Move{
					Expect: f["Expect"],
					Check:  strings.ToLower(strings.Trim(f["Check"], " .)*`")),
				}
			}
		case s.Question == "Cause":
			_, f := splitFields(s.Answer, "Cause")
			d.Cause = strings.Trim(f["Cause"], " .)*`")
		case s.Question == "Solved":
			_, f := splitFields(s.Answer, "Cause")
			d.Solved = f["Cause"]
		}
	}
	for {
		m, ok := moves[fmt.Sprintf("Move %d", len(d.Moves)+1)]
		if !ok {
			return d
		}
		d.Moves = append(d.Moves, m)
	}
}

// Check is one possible check in the key: what it costs and what it returns.
type Check struct {
	Letter string
	Cost   string
	Text   string
}

// Cause is one possible diagnosis in the key.
type Cause struct {
	Number string
	Right  bool
	Text   string
}

// FirstKey is the KEY.md of a first-move exercise.
type FirstKey struct {
	Checks []Check
	Causes []Cause
	Moves  []string // the reference's order
	Cue    string
	Why    string // why that order
}

// ParseFirstKey reads the "## a", "## cause 1" and "## order" sections.
func ParseFirstKey(doc string) FirstKey {
	var k FirstKey
	for _, s := range predict.ParseFenced(doc) {
		meta, text := splitMeta(s.Answer)
		n, isCause := strings.CutPrefix(s.Question, "cause ")
		switch {
		case isCause:
			k.Causes = append(k.Causes, Cause{Number: n, Right: meta["verdict"] == "right", Text: text})
		case s.Question == "order":
			for m := range strings.SplitSeq(meta["moves"], ",") {
				if m = strings.TrimSpace(m); m != "" {
					k.Moves = append(k.Moves, m)
				}
			}
			k.Cue, k.Why = meta["cue"], text
		case len(s.Question) == 1:
			k.Checks = append(k.Checks, Check{Letter: s.Question, Cost: meta["cost"], Text: text})
		}
	}
	return k
}

// Check returns the check with the given letter.
func (k FirstKey) Check(letter string) (Check, bool) {
	for _, c := range k.Checks {
		if c.Letter == letter {
			return c, true
		}
	}
	return Check{}, false
}

// Cause returns the cause with the given number.
func (k FirstKey) Cause(number string) (Cause, bool) {
	for _, c := range k.Causes {
		if c.Number == number {
			return c, true
		}
	}
	return Cause{}, false
}

var listItem = regexp.MustCompile(`(?m)^([a-e1-5])\. \S`)

// Listed returns the letters and numbers a FIRST.md offers.
func Listed(doc string) []string {
	var out []string
	for _, m := range listItem.FindAllStringSubmatch(doc, -1) {
		out = append(out, m[1])
	}
	return out
}
