package c06

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestFortyQueries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queries := 0
		s := &Store{stockOf: func(_ context.Context, ids []int) (map[int]int, error) {
			if len(ids) > 1000 {
				return nil, errors.New("too many ids")
			}
			queries++
			time.Sleep(30 * time.Millisecond)
			found := map[int]int{}
			for _, id := range ids {
				found[id] = 1
			}
			return found, nil
		}}
		ids := make([]int, 20000)
		for i := range ids {
			ids[i] = i
		}
		start := time.Now()
		stock, err := s.Stock(t.Context(), ids)
		if err != nil || len(stock) != 20000 || queries != 40 {
			t.Errorf("%d kinds, %v, %d queries", len(stock), err, queries)
		}
		if took := time.Since(start); took != 1200*time.Millisecond {
			t.Errorf("took %v", took)
		}
	})
}
