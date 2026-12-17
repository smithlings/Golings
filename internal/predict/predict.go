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

// Unanswered returns the questions in doc that have no answer yet.
func Unanswered(doc string) []string {
	var open []string
	for _, s := range Parse(doc) {
		if s.Answer == "" {
			open = append(open, s.Question)
		}
	}
	return open
}
