package stackedretries

import (
	"context"
	"testing"
	"testing/synctest"
)

// pricer fails its first failures calls and then prices everything at 100.
type pricer struct {
	failures, calls int
}

func (p *pricer) Price(ctx context.Context, sku string) (int, error) {
	p.calls++
	if p.calls <= p.failures {
		return 0, errDown
	}
	return 100, nil
}

func TestCartTotal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &Cart{Prices: &pricer{}}
		got, err := c.Total(t.Context(), []string{"a", "b", "c"})
		if err != nil || got != 300 {
			t.Errorf("Total = %d, %v, want 300", got, err)
		}
	})
}
