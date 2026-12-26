package c08

import (
	"context"
	"io"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/time/rate"
)

type Market struct{ searches *rate.Limiter }

func (*Market) find(context.Context, string) ([]string, error) { return nil, nil }
func (*Market) draw(io.Writer, string, any)                    {}

func TestTwentyAndTheRestHearItAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := &Market{rate.NewLimiter(20, 20)}
		time.Sleep(time.Hour) // a quiet hour saves up nothing beyond the twenty
		start, codes := time.Now(), map[int]int{}
		for range 50 {
			w := httptest.NewRecorder()
			m.Search(w, httptest.NewRequest("GET", "/search?q=pears", nil))
			codes[w.Code]++
		}
		if codes[200] != 20 || codes[429] != 30 || time.Since(start) != 0 {
			t.Errorf("answers %v after %v, want 20 times 200 and 30 times 429 at once", codes, time.Since(start))
		}
	})
}
