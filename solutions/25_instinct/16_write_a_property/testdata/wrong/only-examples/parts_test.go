// Wrong: more examples in a table, and no fuzz test.

package writeaproperty

import (
	"slices"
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
		{"Zoë, 20 € 🙂", 5, []string{"Zoë,", " 20 ", "€ ", "🙂"}},
		{"Room 12", 20, []string{"Room 12"}},
	} {
		if got, err := Split(tt.text, tt.limit); err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("Split(%q, %d) = %q, %v, want %q and nil", tt.text, tt.limit, got, err, tt.want)
		}
	}
}
