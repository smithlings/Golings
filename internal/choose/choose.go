// Package choose reads CHOOSE.md and keeps the record of a judging
// exercise: one where, after the tests pass, the learner sees two designs
// that both pass, says which one they would rather change for a coming
// requirement, and only then sees the requirement and both changes.
//
// CHOOSE.md uses the PREDICT.md format: "## " headings, each answered by
// the text under it. The first answer must name A or B. Every heading
// before Reflect must be answered before the reveal. Reflect is the
// question asked after the reveal; the runner adds it to CHOOSE.md if the
// file does not have it.
package choose

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/smithlings/golings/internal/predict"
)

// Reflect is the question asked after the reveal. Any answer completes
// the exercise.
const Reflect = "Which of these is yours closer to?"

// Order says which directory under compare/ is shown as which label.
// Order[0] is shown as A and Order[1] as B.
type Order [2]string

// NewOrder returns a then b, or b then a when swap is true.
func NewOrder(swap bool) Order {
	if swap {
		return Order{"b", "a"}
	}
	return Order{"a", "b"}
}

// Dir returns the directory shown as label ("A" or "B").
func (o Order) Dir(label string) string {
	if label == "B" {
		return o[1]
	}
	return o[0]
}

// Pick returns "A" or "B" when the first word of answer names one of them,
// and "" otherwise. "b, because..." and "**A**" both count.
func Pick(answer string) string {
	word, _, _ := strings.Cut(strings.TrimSpace(answer), " ")
	word = strings.TrimFunc(word, func(r rune) bool { return !unicode.IsLetter(r) })
	switch strings.ToUpper(word) {
	case "A":
		return "A"
	case "B":
		return "B"
	}
	return ""
}

// Status is how far a CHOOSE.md has got.
type Status struct {
	Open      []string // questions before the reveal with no answer yet
	BadPick   bool     // the first answer names neither A nor B
	Reflected bool     // Reflect has an answer
}

// Ready reports whether the choice is made and the reveal can be shown.
func (s Status) Ready() bool { return len(s.Open) == 0 && !s.BadPick }

// Read returns the status of doc.
func Read(doc string) Status {
	var s Status
	sections := predict.Parse(doc)
	for i, sec := range sections {
		switch {
		case sec.Question == Reflect:
			s.Reflected = sec.Answer != ""
		case sec.Question == predict.Submit:
			if !sec.Submitted() {
				s.Open = append(s.Open, sec.Question)
			}
		case sec.Answer == "":
			s.Open = append(s.Open, sec.Question)
		case i == 0:
			s.BadPick = Pick(sec.Answer) == ""
		}
	}
	return s
}

// Record is what the runner keeps about one judging exercise: the order
// the designs were shown in and the first CHOOSE.md that made a choice.
type Record struct {
	Order Order
	First string // "" until the learner has chosen
}

// Choice returns the label picked in the first answer.
func (r Record) Choice() string {
	if s := predict.Parse(r.First); len(s) > 0 {
		return Pick(s[0].Answer)
	}
	return ""
}

// Why returns the questions and answers of the first choice, other than
// the pick itself.
func (r Record) Why() []predict.Section {
	s := predict.Parse(r.First)
	if len(s) < 2 {
		return nil
	}
	return s[1:]
}

const orderPrefix = "order: "

// Load reads the record at path. If there is none, it creates one with
// the order from swap, so the labels stay the same from the first time the
// designs are shown.
func Load(path string, swap func() bool) (Record, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		r := Record{Order: NewOrder(swap())}
		return r, r.save(path)
	}
	if err != nil {
		return Record{}, err
	}
	head, rest, _ := strings.Cut(string(data), "\n")
	switch strings.TrimPrefix(head, orderPrefix) {
	case "ab":
		return Record{Order: NewOrder(false), First: rest}, nil
	case "ba":
		return Record{Order: NewOrder(true), First: rest}, nil
	}
	return Record{}, fmt.Errorf("%s: first line is %q, want %q or %q", path, head, orderPrefix+"ab", orderPrefix+"ba")
}

// Keep stores doc as the first choice unless one is stored already, and
// returns the record as saved. Later edits to CHOOSE.md do not change it.
func Keep(path string, r Record, doc string) (Record, error) {
	if r.First != "" {
		return r, nil
	}
	r.First = doc
	return r, r.save(path)
}

func (r Record) save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body := orderPrefix + r.Order[0] + r.Order[1] + "\n" + r.First
	return os.WriteFile(path, []byte(body), 0o644)
}

// AddReflect appends the Reflect heading to doc if it is not there.
func AddReflect(doc string) (string, bool) {
	for _, s := range predict.Parse(doc) {
		if s.Question == Reflect {
			return doc, false
		}
	}
	if doc != "" && !strings.HasSuffix(doc, "\n") {
		doc += "\n"
	}
	return doc + "\n## " + Reflect + "\n\n", true
}
