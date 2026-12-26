package predict

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want []Section
	}{
		{"empty", "", nil},
		{"instructions only", "# Predict\n\nAnswer below.\n", nil},
		{
			"unanswered",
			"# Predict\n\n## What does it print?\n\n## Worst input?\n",
			[]Section{{Question: "What does it print?"}, {Question: "Worst input?"}},
		},
		{
			"answered, multi-line, CRLF",
			"intro\r\n## Q1\r\n  200  \r\n\r\nbecause\r\n## Q2\r\nx\r\n",
			[]Section{{"Q1", "  200  \n\nbecause"}, {"Q2", "x"}},
		},
		{
			"no trailing newline",
			"## Q\nanswer",
			[]Section{{"Q", "answer"}},
		},
		{
			"a ### heading is part of the answer",
			"## Q\n### note\n",
			[]Section{{"Q", "### note"}},
		},
		{
			"## without a space is not a question",
			"##Q\n## Real\n",
			[]Section{{Question: "Real"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse(tc.doc)
			if !slices.Equal(got, tc.want) {
				t.Errorf("Parse(%q) = %q, want %q", tc.doc, got, tc.want)
			}
		})
	}
}

func TestUnanswered(t *testing.T) {
	tests := []struct {
		doc  string
		want []string
	}{
		{"", nil},
		{"## A\n\n   \n## B\nyes\n## C\n", []string{"A", "C"}},
		{"## A\nyes\n## B\nno\n", nil},
	}
	for _, tc := range tests {
		if got := Unanswered(tc.doc); !slices.Equal(got, tc.want) {
			t.Errorf("Unanswered(%q) = %q, want %q", tc.doc, got, tc.want)
		}
	}
}

func TestUnansweredSubmit(t *testing.T) {
	head := "## Q\nan answer\n## " + Submit + "\n"
	for _, tc := range []struct {
		tail string
		open int
	}{{"", 1}, {"y\n", 1}, {"ye\n", 1}, {"yes\n", 0}, {"Yes.\n", 0}} {
		if got := Unanswered(head + tc.tail); len(got) != tc.open {
			t.Errorf("submit %q: %d open, want %d", tc.tail, len(got), tc.open)
		}
	}
	if got := Unanswered("## Q\nan answer\n"); len(got) != 0 {
		t.Errorf("a file without the submit question: %v open, want none", got)
	}
}

func TestBlock(t *testing.T) {
	for text, want := range map[string]string{
		"\n   \n\t\n    a\n  b\n\n  \n": "    a\n  b",
		"a\n    b":                      "a\n    b",
		"   ":                           "",
		"\n  \n":                        "",
	} {
		if got := Block(text); got != want {
			t.Errorf("Block(%q) = %q, want %q", text, got, want)
		}
	}
	if open := Unanswered("## Q\n\n    a\n\n## " + Submit + "\n\n  yes\n"); len(open) != 0 {
		t.Errorf("an indented yes is a yes: %q", open)
	}
}

func TestLooksLikeSubmit(t *testing.T) {
	for question, want := range map[string]bool{
		Submit: false,
		"Ready? Write yes below once your answer is final.": true,
		"ready?":                     true,
		"What does Slip return?":     false,
		"Is the list ready by then?": false,
	} {
		if got := LooksLikeSubmit(question); got != want {
			t.Errorf("LooksLikeSubmit(%q) = %v", question, got)
		}
	}
}
