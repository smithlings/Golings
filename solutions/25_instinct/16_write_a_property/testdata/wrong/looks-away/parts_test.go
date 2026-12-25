// Wrong: the property failed on Split, and got a condition instead of Split getting a repair.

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
	f.Add("See you on Monday", 7)
	f.Add("Zoë, 20 € 🙂", 5)
	f.Add("caf\xe9 at 4", 4) // Latin-1, not UTF-8
	f.Fuzz(func(t *testing.T, text string, limit int) {
		parts, err := Split(text, limit)
		if limit < 4 {
			if err == nil {
				t.Errorf("Split(%q, %d) = %q and no error, want an error", text, limit, parts)
			}
			return
		}
		if err != nil {
			t.Fatalf("Split(%q, %d): %v", text, limit, err)
		}
		if strings.Join(parts, "") != text {
			t.Errorf("Split(%q, %d) = %q, and together that is another text", text, limit, parts)
		}
		for i, part := range parts {
			if len(part) < 1 || len(part) > limit {
				t.Errorf("Split(%q, %d) = %q, and %q has %d bytes", text, limit, parts, part, len(part))
			}
			if utf8.ValidString(text) && i < len(parts)-1 && len(part) < limit-3 {
				t.Errorf("Split(%q, %d) = %q, and %q has only %d bytes", text, limit, parts, part, len(part))
			}
			if utf8.ValidString(text) && !utf8.ValidString(part) {
				t.Errorf("Split(%q, %d) = %q, and %q has half a character", text, limit, parts, part)
			}
		}
	})
}
