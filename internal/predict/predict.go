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
	Answer   string // trimmed; empty when unanswered
}

// Parse returns the questions in doc, in order.
func Parse(doc string) []Section {
	var sections []Section
	var answer []string
	flush := func() {
		if len(sections) > 0 {
			sections[len(sections)-1].Answer = strings.TrimSpace(strings.Join(answer, "\n"))
		}
		answer = answer[:0]
	}
	for line := range strings.Lines(doc) {
		line = strings.TrimRight(line, "\r\n")
		if q, ok := strings.CutPrefix(line, "## "); ok {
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

// Submit is the last question of a shipped PREDICT.md or CHOOSE.md. The
// runner keeps the answers only once it is answered "yes", so an editor that
// saves as you type cannot lock in half a sentence. A file without this
// question is read as it always was.
const Submit = "Ready? Write yes below once your answers are final."

// Submitted reports whether s is the Submit question with a yes.
func (s Section) Submitted() bool {
	return s.Question == Submit && strings.EqualFold(strings.TrimRight(s.Answer, ". "), "yes")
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
