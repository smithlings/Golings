// I AM NOT DONE

// This exercise imports a batch of records with errgroup, uuid, wrapped
// errors, strings and slices.
//
// Validate everything first and save nothing if any input is bad. Then save
// concurrently, because each save is a network round trip. The test
// compares results with go-cmp and ignores the generated IDs.
//
// TODO: implement Import. It should:
//   - trim each name. An empty name fails the whole import, before anything
//     is saved, with an error wrapping ErrInvalidName that gives the 0-based
//     index ("name 2: ...")
//   - give every student a fresh version 7 UUID from the standard library's
//     uuid package (uuid.NewV7, Go 1.27)
//   - save with an errgroup, at most 4 saves at once, passing the group's
//     context to save
//   - return the students in input order, or the first save error
//
// Ask yourself: Which work must finish before any save, and which can run at
// the same time?
package importer

import (
	"context"
	"errors"
	"uuid"
)

var ErrInvalidName = errors.New("invalid name")

type Student struct {
	ID   uuid.UUID
	Name string
}

type SaveFunc func(ctx context.Context, s Student) error

func Import(ctx context.Context, names []string, save SaveFunc) ([]Student, error) {
	return nil, errors.New("not implemented")
}
