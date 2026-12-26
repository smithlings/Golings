// This exercise imports a batch of records with errgroup, uuid, wrapped
// errors, strings and slices.
//
// Validate everything first and save nothing if any input is bad. Then save
// concurrently, because each save is a network round trip. The test
// compares results with go-cmp and ignores the generated IDs.
//
// The standard library's uuid package (Go 1.27) generates version 7 UUIDs.
//
// Ask yourself: Which work must finish before any save, and which can run at
// the same time?
//
// Done when:
//
//   - Import returns a Student per name, in input order. The name is trimmed,
//     and the ID is a fresh version 7 UUID.
//   - Saves run at the same time, at most 4 at once.
//   - If a name is blank, Import saves nothing. Its error wraps ErrInvalidName
//     and gives the index, counted from 0: "name 2: ...".
//   - If a save fails, Import cancels the context of the saves still running
//     and returns the error of the save that failed.
//   - Cancelling ctx reaches the saves too.
package importer

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"uuid"

	"golang.org/x/sync/errgroup"
)

var ErrInvalidName = errors.New("invalid name")

type Student struct {
	ID   uuid.UUID
	Name string
}

type SaveFunc func(ctx context.Context, s Student) error

func Import(ctx context.Context, names []string, save SaveFunc) ([]Student, error) {
	students := make([]Student, len(names))
	for i, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("name %d: blank: %w", i, ErrInvalidName)
		}
		students[i] = Student{ID: uuid.NewV7(), Name: name}
	}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(4)
	for _, s := range students {
		g.Go(func() error { return save(ctx, s) })
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return students, nil
}
