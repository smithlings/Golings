// Wrong: two people at a table can have the same allergy, and the dishes are still wrong.

package kitchen

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
)

// WriteList writes the list that hangs in the kitchen.
func WriteList(w io.Writer, guests []Guest) error {
	byTable := slices.SortedStableFunc(slices.Values(guests), func(a, b Guest) int {
		return cmp.Or(cmp.Compare(a.Table, b.Table), strings.Compare(a.Name, b.Name))
	})
	last := ""
	for _, g := range byTable {
		if g.Allergy == last {
			g.Allergy = ""
		} else {
			last = g.Allergy
		}
		line := fmt.Sprintf("table %d  %-6s %s", g.Table, g.Name, strings.Join(g.Dishes, ", "))
		if g.Allergy != "" {
			line += "  !! " + strings.ToUpper(g.Allergy)
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}
