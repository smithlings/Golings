// Sound: takes one part after the other off the text, without examples to begin with. Split goes over the characters, not back from the cut.

package writeaproperty

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// These examples pass with Split, and with all six broken copies of it.
func TestSplit(t *testing.T) {
	for _, tt := range []struct {
		text  string
		limit int
		want  []string
	}{
		{"Appointment", 8, []string{"Appointm", "ent"}},
		{"Room 12", 20, []string{"Room 12"}},
	} {
		if got, err := Split(tt.text, tt.limit); err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("Split(%q, %d) = %q, %v, want %q and nil", tt.text, tt.limit, got, err, tt.want)
		}
	}
}

func FuzzSplit(f *testing.F) {
	f.Fuzz(func(t *testing.T, text string, limit int) {
		parts, err := Split(text, limit)
		if limit < utf8.UTFMax {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		rest := text
		for n, part := range parts {
			after, ok := strings.CutPrefix(rest, part)
			switch {
			case !ok:
				t.Fatalf("part %d is %q, and the text goes on with %q", n, part, rest)
			case part == "", len(part) > limit, after != "" && len(part)+3 < limit:
				t.Fatalf("part %d of %q has %d bytes, and the limit is %d", n, text, len(part), limit)
			case utf8.ValidString(rest) && !utf8.ValidString(after):
				t.Fatalf("part %d of %q ends inside a character", n, text)
			}
			rest = after
		}
		if rest != "" {
			t.Fatalf("%q is in none of the parts", rest)
		}
	})
}
