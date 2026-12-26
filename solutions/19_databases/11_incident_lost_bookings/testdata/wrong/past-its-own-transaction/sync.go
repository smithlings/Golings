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
			if err := saveMember(ctx, s.db, m); err != nil {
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
