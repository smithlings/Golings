// Package predict reads PREDICT.md, the file in which a learner answers
// questions about an exercise before its tests are allowed to run.
//
// Each question is a "## " heading. Its answer is every line up to the next
// heading. Text above the first heading is instructions and is ignored.
package predict

import "strings"

// Section is one question and the learner's answer to it.
type Section struct {
	Question string
	Answer   string // as Block returns it; empty when unanswered
}

// Parse returns the questions in doc, in order.
func Parse(doc string) []Section { return parse(doc, false) }

// ParseFenced is Parse for files that show code: a "## " line inside a ```
// block is not a heading.
func ParseFenced(doc string) []Section { return parse(doc, true) }

func parse(doc string, fences bool) []Section {
	var sections []Section
	var answer []string
	inside := false
	flush := func() {
		if len(sections) > 0 {
			sections[len(sections)-1].Answer = Block(strings.Join(answer, "\n"))
		}
		answer = answer[:0]
	}
	for line := range strings.Lines(doc) {
		line = strings.TrimRight(line, "\r\n")
		if fences && strings.HasPrefix(strings.TrimSpace(line), "```") {
			inside = !inside
		}
		if q, ok := strings.CutPrefix(line, "## "); ok && !inside {
			flush()
			sections = append(sections, Section{Question: strings.TrimSpace(q)})
			continue
		}
		if len(sections) > 0 {
			answer = append(answer, line)
		}
	}
	flush()
	return sections
}

// Block returns text without the blank lines around it. The first line keeps
// its indentation: a log or a table that is shown to the learner may start there.
func Block(text string) string {
	text = strings.TrimRight(text, " \t\r\n")
	for {
		line, rest, more := strings.Cut(text, "\n")
		if !more || strings.TrimSpace(line) != "" {
			return text
		}
		text = rest
	}
}

// Submit is the last question of a shipped PREDICT.md or CHOOSE.md. The
// runner keeps the answers only once it is answered "yes", so an editor that
// saves as you type cannot lock in half a sentence. A file without this
// question needs no yes.
const Submit = "Ready? Write yes below once your answers are final."

// LooksLikeSubmit reports whether a question is meant as Submit and is written in
// another way. The runner would take it for a question about the code.
func LooksLikeSubmit(question string) bool {
	return question != Submit && strings.HasPrefix(strings.ToLower(question), "ready")
}

// Submitted reports whether s is the Submit question with a yes.
func (s Section) Submitted() bool {
	return s.Question == Submit && strings.EqualFold(strings.Trim(s.Answer, ". \t"), "yes")
}

// Unanswered returns the questions in doc that have no answer yet.
func Unanswered(doc string) []string {
	var open []string
	for _, s := range Parse(doc) {
		if s.Question == Submit {
			if !s.Submitted() {
				open = append(open, s.Question)
			}
			continue
		}
		if s.Answer == "" {
			open = append(open, s.Question)
		}
	}
	return open
}
