package c11

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestTooManyRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var films []Film
		for i := range 40 {
			films = append(films, Film{Title: fmt.Sprintf("film %02d", i)})
		}
		requests := 0
		s := &Site{rating: func(_ context.Context, f Film) float64 {
			requests++
			time.Sleep(20 * time.Millisecond)
			var n int
			fmt.Sscanf(f.Title, "film %d", &n)
			return float64(40 - n)
		}}
		mixed := slices.Clone(films)
		for i := range mixed {
			j := i * 17 % 40
			mixed[i] = films[j]
		}
		for _, tt := range []struct {
			name  string
			films []Film
			least time.Duration
		}{
			{"in order", films, 1560 * time.Millisecond},
			{"mixed", mixed, 3 * time.Second},
		} {
			requests = 0
			start := time.Now()
			if got := s.ByRating(t.Context(), tt.films); !slices.Equal(got, films) {
				t.Errorf("%s: wrong order", tt.name)
			}
			if took := time.Since(start); requests < 78 || took < tt.least {
				t.Errorf("%s: %d requests in %v", tt.name, requests, took)
			}
		}
	})
}
