// I AM NOT DONE

// Ticket 2093, from the kitchen, on Sunday. Urgent:
//
//	Last night the list said "NUTS" for Mr Bell at table 4. He has no allergy,
//	and he waited half an hour for a dish without nuts. The same happened at
//	other tables. We checked the bookings on the screen, and they are right. It
//	is only our list. Next time it may be the other way round, and somebody ends
//	up in hospital.
//
//	By the way, some orders are wrong as well. Ada wanted soup. The list says cake.
//
// The colleague on call has collected what is known in saturday.txt. Read it
// and the code, and fill in PREDICT.md first.
//
// Done when:
//
//   - FetchGuests returns every Guest just as the booking service sent it, in the
//     same order. A field that the service left out is empty.
//   - it returns an error, and no guests, if the service answers with another
//     status than 200 or if its answer breaks off.
//   - WriteList writes the guests by table, and by name at the same table. It
//     leaves the slice it was given in its order.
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
	for _, g := range byTable {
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
