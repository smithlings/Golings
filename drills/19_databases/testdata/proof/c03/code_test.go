package c03

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestFourQueries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Store{SeedsFor: func(context.Context, string) ([]string, error) {
			time.Sleep(5 * time.Millisecond)
			return []string{"peas"}, nil
		}}
		start := time.Now()
		pages, err := s.Calendar(t.Context())
		if took := time.Since(start); err != nil || len(pages) != 4 || took > 100*time.Millisecond {
			t.Errorf("%d pages, %v, after %v", len(pages), err, took)
		}
	})
}
