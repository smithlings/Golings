// Wrong: one property only. The parts give the text again, and nobody looks at their size.

package writeaproperty

import (
	"slices"
	"strings"
	"testing"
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
	})
}
