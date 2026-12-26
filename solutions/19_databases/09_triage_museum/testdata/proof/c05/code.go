package c05

import (
	"context"
	"strings"
)

func (s *Store) Labels(ctx context.Context, ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	list := strings.Join(ids, ", ")
	return s.texts(ctx, "SELECT title FROM objects WHERE id IN ("+list+") ORDER BY id")
}
