// Wrong: save gets context.Background(), which nothing ever cancels.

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

	g, _ := errgroup.WithContext(ctx)
	g.SetLimit(4)
	for _, s := range students {
		g.Go(func() error { return save(context.Background(), s) })
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return students, nil
}
