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
// Done when: Import returns a Student per name, trimmed, in input order, each
// with a fresh version 7 UUID, saved concurrently with at most 4 saves at
// once; a blank name saves nothing and returns an error wrapping
// ErrInvalidName that gives its 0-based index ("name 2: ..."); and a
// failed save returns that save's error.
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
