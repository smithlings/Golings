package c11

import (
	"cmp"
	"context"
	"slices"
)

type Film struct{ Title string }

type Site struct {
	rating func(ctx context.Context, f Film) float64
}

func (s *Site) ByRating(ctx context.Context, films []Film) []Film {
	sorted := slices.Clone(films)
	slices.SortFunc(sorted, func(a, b Film) int {
		return cmp.Or(
			cmp.Compare(s.rating(ctx, b), s.rating(ctx, a)),
			cmp.Compare(a.Title, b.Title),
		)
	})
	return sorted
}
