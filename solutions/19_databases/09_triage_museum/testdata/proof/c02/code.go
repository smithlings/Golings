package c02

import (
	"context"
)

func (s *Store) Sorted(ctx context.Context, sort string) ([]Member, error) {
	columns := map[string]string{
		"name":   "name",
		"newest": "joined DESC, name",
		"city":   "city, name",
	}
	order, ok := columns[sort]
	if !ok {
		order = "name"
	}
	return s.members(ctx, "SELECT name, city FROM members ORDER BY "+order)
}
