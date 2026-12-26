package judgement

import (
	"slices"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/predict"
)

func TestUnreadableKey(t *testing.T) {
	const review = "# Key\n\n## a.go:3-4\nkind: problem\nalso: 5, 7-8, b.go:9\ncue: x-y\nText.\n"
	const first = "# Key\n\n## a\ncost: an hour\nText.\n\n## cause 1\nverdict: right\nText.\n\n## order\nmoves: a, b\ncue: x\nText.\n"
	tests := []struct {
		name, kind, doc, old, new string
		want                      []string
	}{
		{"good review", "REVIEW.md", review, "", "", nil},
		{"good first move", "FIRST.md", first, "", "", nil},
		{"good triage", "TRIAGE.md", "# Key\n\n## 1\n\nverdict: fine\ncue: x\n\nText.\n```\n## 2\nalso: x\n```\n", "", "", nil},
		{"every also entry", "REVIEW.md", review, "5, 7-8, b.go:9", "24}, {b.go:9}, 8-7,", []string{
			`KEY.md:5: also has "24}", want lines such as 50, 61-63, other.go:31-32`,
			`KEY.md:5: also has "{b.go:9}", want lines such as 50, 61-63, other.go:31-32`,
			`KEY.md:5: also has "8-7", want lines such as 50, 61-63, other.go:31-32`,
			`KEY.md:5: also has "", want lines such as 50, 61-63, other.go:31-32`,
		}},
		{"a skipped entry", "REVIEW.md", review, "## a.go:3-4", "## {a.go|x}", []string{`KEY.md:3: the heading "{a.go|x}" is not file:line or file:line-line`}},
		{"a mistyped field", "REVIEW.md", review, "also:", "alos:", []string{
			`KEY.md:5: "alos: 5, 7-8, b.go:9" is read as text. The fields here are kind, also, cue, right below the heading`,
			`KEY.md:6: "cue: x-y" is read as text. The fields here are kind, also, cue, right below the heading`,
		}},
		{"a field without its colon", "REVIEW.md", review, "cue: x-y", "cue x-y", []string{`KEY.md:6: "cue x-y" is read as text. The fields here are kind, also, cue, right below the heading`}},
		{"bad kind", "REVIEW.md", review, "problem", "bug", []string{`KEY.md:4: kind is "bug", want problem, extra, fine or style`}},
		{"no kind", "REVIEW.md", review, "kind: problem\n", "", []string{`KEY.md:3: there is no kind below "a.go:3-4"`}},
		{"a field twice", "REVIEW.md", review, "cue: x-y", "also: 9\ncue: {x}", []string{`KEY.md:6: also is there twice`, `KEY.md:7: cue is "{x}", want one cue such as weak-test`}},
		{"an empty field", "REVIEW.md", review, " 5, 7-8, b.go:9", "", []string{`KEY.md:5: also is empty`}},
		{"a heading without its space", "FIRST.md", first, "## cause", "##cause", []string{`KEY.md:7: "##cause 1" is not read as a heading, which starts with "## "`, `KEY.md:8: "verdict: right" is read as text. The fields here are cost, right below the heading`}},
		{"a cause without a number", "FIRST.md", first, "## cause 1\nverdict: right\n", "## cause\n", []string{`KEY.md:7: the heading "cause" is not a check letter, "cause N" or "order"`}},
		{"bad verdict of a cause", "FIRST.md", first, "right", "Right", []string{`KEY.md:8: verdict is "Right", want right or wrong`}},
		{"bad moves", "FIRST.md", first, "a, b", "a, {b}", []string{`KEY.md:12: moves has "{b}", want check letters such as b, d`}},
		{"a heading twice", "FIRST.md", first, "## order", "## a\n## order", []string{`KEY.md:11: the heading "a" is there twice`}},
		{"an open fence", "FIRST.md", first, "Text.", "```", []string{"KEY.md:5: this ``` fence is not closed, so no heading below it is read"}},
	}
	for _, tc := range tests {
		doc := strings.Replace(tc.doc, tc.old, tc.new, 1)
		if got := UnreadableKey(doc, tc.kind); !slices.Equal(got, tc.want) {
			t.Errorf("%s:\ngot  %q\nwant %q", tc.name, got, tc.want)
		}
	}
}

func TestUnreadableDoc(t *testing.T) {
	const triage = "# T\n\n## 1. One\n\nx\n\nVerdict:\nWhy:\nSure:\n\n## Next time\n"
	const review = "# R\n\n## Your comments\n\n## Next time\n\n## " + predict.Submit + "\n"
	first := "# F\n\n" + strings.Join([]string{"## Move 1", "## Move 2", "## Move 3", "## Move 4", "## Move 5"}, "\n\nExpect:\nCheck:\n\n") + "\n\nExpect:\nCheck:\n\n## Cause\n\nCause:\n\n## Next time\n"
	tests := []struct {
		kind, doc, old, new string
		want                []string
	}{
		{"TRIAGE.md", triage, "", "", nil},
		{"REVIEW.md", review, "", "", nil},
		{"FIRST.md", first, "", "", nil},
		{"TRIAGE.md", triage, "1. One", "1 One", []string{`TRIAGE.md:3: the heading "1 One" is not a case, such as "1. A title"`}},
		{"TRIAGE.md", triage, "Why:", "Why", []string{`TRIAGE.md:3: there is no line "Why:" below "1. One"`}},
		{"REVIEW.md", review, "Your comments", "Comments", []string{`REVIEW.md:3: the heading "Comments" is not one of Your comments, Next time, ` + predict.Submit, `REVIEW.md: the heading "Your comments" is missing`}},
		{"FIRST.md", first, "## Move 5", "## Move 6", []string{`FIRST.md:23: the heading "Move 6" is not one of Move 1, Move 2, Move 3, Move 4, Move 5, Cause, Next time`, `FIRST.md: the heading "Move 5" is missing`}},
	}
	for _, tc := range tests {
		if got := UnreadableDoc(strings.Replace(tc.doc, tc.old, tc.new, 1), tc.kind, false); !slices.Equal(got, tc.want) {
			t.Errorf("%s, %q for %q:\ngot  %q\nwant %q", tc.kind, tc.new, tc.old, got, tc.want)
		}
	}
	if got := UnreadableDoc("# D\n\n## 1. One\n\nx\n", "TRIAGE.md", true); got != nil {
		t.Errorf("a drill without answer lines: %q", got)
	}
}
