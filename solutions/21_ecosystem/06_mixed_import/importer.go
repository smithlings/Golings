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
