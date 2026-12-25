package c01

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
)

type Market struct {
	stalls []string
	mu     sync.Mutex
	sent   []string
	failed chan struct{}
}

func (m *Market) ordersFor(stall string) string { return "orders of " + stall }

// mail fails for the baker, and only then goes on with the others.
func (m *Market) mail(ctx context.Context, stall, text string) error {
	if stall == "baker" {
		defer close(m.failed)
		return errors.New("no such address")
	}
	<-m.failed
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, stall)
	return nil
}

func TestTheOthersGetTheirs(t *testing.T) {
	m := &Market{stalls: []string{"cheese", "baker", "fish", "flowers"}, failed: make(chan struct{})}
	err := m.SendOrders(t.Context())
	slices.Sort(m.sent)
	if want := []string{"cheese", "fish", "flowers"}; !slices.Equal(m.sent, want) {
		t.Errorf("sent to %v, want %v", m.sent, want)
	}
	if err == nil || !strings.Contains(err.Error(), "baker") {
		t.Errorf("the error is %v, want the baker in it", err)
	}
}
