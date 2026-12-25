// I AM NOT DONE

// Ticket 2203, from the reception of the tennis hall, on Friday:
//
//	Members stand at the counter in the evening and their court is not booked,
//	although they have our mail that confirms it. The courts have been given to
//	other people by then. It was one member on Monday, and now I know of four.
//	On some of their cards the number of the locker is missing as well.
//
// The colleague on call has put what is known into findings.txt. Read it and the
// three files, and fill in PREDICT.md first.
//
// Done when: Sync brings the members of the hall to the state of a feed, which
// lists all members as the office knows them, each once.
//
//   - A member who is new in the feed is added, and one whose name or street has
//     changed gets the new ones. A Result names the IDs of both, sorted.
//   - What the reception has entered for a member stays: the number of the locker
//     and every Booking. A booking also keeps its ID, because the mail names it.
//   - A member who is no longer in the feed is deleted, together with the
//     bookings, and is in the Result as Gone.
//   - A feed that is broken or empty changes nothing, and neither does a Sync
//     whose ctx has ended or whose store fails. All of them return an error.
//   - AddBooking refuses a member who does not exist.
//
// The database of the hall is in use and has the tables described in store.go. Open
// opens it as a Store.
package lostbookings

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"slices"
)

// Result says what a Sync has changed, by the IDs of the members.
type Result struct {
	New     []int64
	Changed []int64
	Gone    []int64
}

// Sync runs every night at one. It reads the feed of the office and writes the
// differences into the store.
func Sync(ctx context.Context, s *Store, feed io.Reader) (Result, error) {
	members, err := ReadFeed(feed)
	if err != nil {
		return Result{}, fmt.Errorf("read feed: %w", err)
	}
	var res Result
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		known, err := allMembers(ctx, tx)
		if err != nil {
			return err
		}
		for _, m := range members {
			old, ok := known[m.ID]
			delete(known, m.ID)
			switch {
			case !ok:
				res.New = append(res.New, m.ID)
			case old != m:
				res.Changed = append(res.Changed, m.ID)
			default:
				continue // nothing to write
			}
			if err := saveMember(ctx, tx, m); err != nil {
				return fmt.Errorf("save member %d: %w", m.ID, err)
			}
		}
		// Whoever is left was not in the feed.
		for id := range known {
			if err := deleteMember(ctx, tx, id); err != nil {
				return fmt.Errorf("delete member %d: %w", id, err)
			}
			res.Gone = append(res.Gone, id)
		}
		return nil
	})
	if err != nil {
		return Result{}, fmt.Errorf("sync members: %w", err)
	}
	slices.Sort(res.New)
	slices.Sort(res.Changed)
	slices.Sort(res.Gone)
	return res, nil
}
