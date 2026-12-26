package nightly

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// firm is what a supplier's server does when it is asked for its list.
type firm struct {
	list string
	err  error
	took time.Duration
}

// night plays the suppliers, the store and the mail provider.
type night struct {
	firms    map[string]firm
	mailTook time.Duration
	saveTook map[string]time.Duration // by the name of the supplier
	saveErr  map[string]error

	mu     sync.Mutex
	now    int // so many suppliers are being asked or saved
	most   int
	stored int
	sent   []Mail
}

func (n *night) Fetch(ctx context.Context, url string) (io.ReadCloser, error) {
	n.working(1)
	defer n.working(-1)
	f := n.firms[url]
	if err := pause(ctx, f.took); err != nil {
		return nil, err
	}
	return io.NopCloser(strings.NewReader(f.list)), f.err
}

func (n *night) SavePrices(ctx context.Context, prices []Price) error {
	n.working(1)
	defer n.working(-1)
	name := ""
	if len(prices) > 0 {
		name = prices[0].Supplier
	}
	if err := pause(ctx, n.saveTook[name]); err != nil {
		return err
	}
	if err := n.saveErr[name]; err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.stored += len(prices)
	return nil
}

func (n *night) working(d int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.now += d
	n.most = max(n.most, n.now)
}

func (n *night) Send(ctx context.Context, m Mail) error {
	if err := pause(ctx, n.mailTook); err != nil {
		return err
	}
	n.sent = append(n.sent, m)
	return nil
}

func pause(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func (n *night) job() *Job {
	return &Job{
		Suppliers: []Supplier{{"Hart Tools", "hart"}, {"Green & Co", "green"}, {"Potter", "potter"}},
		Source:    n, Store: n, Mailer: n,
		Office: "purchasing@shop.example.com",
	}
}

func newNight() *night {
	return &night{mailTook: 2 * time.Second, firms: map[string]firm{
		"hart":   {list: "hammer;1995\nsaw;2450\n", took: 90 * time.Second},
		"green":  {list: "tulip bulbs;499\nspade;1650\n", took: 20 * time.Second},
		"potter": {list: "", took: time.Second},
	}}
}

func TestOrdinaryNight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNight()
		if err := n.job().Run(t.Context()); err != nil {
			t.Errorf("all suppliers and the mail provider were fine, and Run returned: %v", err)
		}
		if n.stored != 4 {
			t.Errorf("%d prices in the store, want 4", n.stored)
		}
		if len(n.sent) != 1 {
			t.Fatalf("the office got %d mails, want 1", len(n.sent))
		}
		want := Mail{
			To:      "purchasing@shop.example.com",
			Subject: "Price import: 4 prices from 3 suppliers",
			Body:    "Hart Tools: 2 prices\nGreen & Co: 2 prices\nPotter: 0 prices\n",
		}
		if n.sent[0] != want {
			t.Errorf("the office got\n%+v, want\n%+v", n.sent[0], want)
		}
	})
}

func TestEightAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNight()
		n.saveTook = map[string]time.Duration{}
		j := n.job()
		for i := range 35 {
			name := fmt.Sprint("firm ", i)
			n.firms[name] = firm{list: "nails;199\n", took: time.Second}
			n.saveTook[name] = time.Second
			j.Suppliers = append(j.Suppliers, Supplier{name, name})
		}
		start := time.Now()
		if err := j.Run(t.Context()); err != nil {
			t.Errorf("38 suppliers were fine, and Run returned: %v", err)
		}
		if took := time.Since(start); took > 94*time.Second {
			t.Errorf("the slowest supplier took 90 seconds and the mail 2, and Run took %v, want 1m32s: the other suppliers should not wait for the slow one", took)
		}
		if n.most != 8 {
			t.Errorf("there are 38 suppliers, and Run loaded or saved the prices of %d of them at the same time, want 8", n.most)
		}
	})
}

func TestOneFails(t *testing.T) {
	broken := errors.New("connection refused")
	for _, tt := range []struct {
		what    string
		prepare func(n *night)
	}{
		{"a supplier failed", func(n *night) {
			n.firms["green"] = firm{err: broken, took: 5 * time.Second}
		}},
		{"a supplier failed while the prices of another were being saved", func(n *night) {
			n.firms["green"] = firm{err: broken, took: 5 * time.Second}
			n.firms["hart"] = firm{list: "hammer;1995\n", took: time.Second}
			n.saveTook = map[string]time.Duration{"Hart Tools": time.Hour}
		}},
		{"the store failed", func(n *night) {
			n.firms["green"] = firm{list: "spade;1650\n", took: 5 * time.Second}
			n.saveErr = map[string]error{"Green & Co": broken}
		}},
	} {
		synctest.Test(t, func(t *testing.T) {
			n := newNight()
			tt.prepare(n)
			start := time.Now()
			err := n.job().Run(t.Context())
			if !errors.Is(err, broken) {
				t.Errorf("%s, and Run returned the error %v, want one that wraps %q", tt.what, err, broken)
			}
			if took := time.Since(start); took != 5*time.Second {
				t.Errorf("%s after 5s, and Run returned after %v: it went on with the others", tt.what, took)
			}
			if len(n.sent) != 0 {
				t.Errorf("%s, and the office got a summary all the same", tt.what)
			}
		})
	}
}

func TestStopped(t *testing.T) {
	for _, tt := range []struct {
		during string
		after  time.Duration
	}{
		{"the import", 30 * time.Second},
		{"the sending of the mail", 91 * time.Second},
	} {
		synctest.Test(t, func(t *testing.T) {
			n := newNight()
			ctx, cancel := context.WithTimeout(t.Context(), tt.after)
			defer cancel()
			start := time.Now()
			err := n.job().Run(ctx)
			if err == nil {
				t.Errorf("ctx ended during %s, and Run returned no error, want one for which errors.Is(err, context.DeadlineExceeded) is true", tt.during)
			} else if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("ctx ended during %s, and Run returned the error %q. errors.Is(err, context.DeadlineExceeded) is false, want true: the error %q has to be wrapped with %%w", tt.during, fmt.Sprint(err), context.DeadlineExceeded)
			}
			if took := time.Since(start); took != tt.after {
				t.Errorf("ctx ended during %s, after %v, and Run returned after %v", tt.during, tt.after, took)
			}
			if len(n.sent) != 0 {
				t.Errorf("ctx ended during %s, and the mail was sent all the same", tt.during)
			}
		})
	}
}

func TestMailProviderHangs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNight()
		n.mailTook = time.Hour
		start := time.Now()
		if err := n.job().Run(t.Context()); err == nil {
			t.Error("the mail provider never answered, and Run returned no error")
		}
		if took := time.Since(start) - 90*time.Second; took != 30*time.Second {
			t.Errorf("the mail provider never answered, and Run gave up after %v, want 30s", took)
		}
		if n.stored != 4 {
			t.Errorf("%d prices in the store, want 4", n.stored)
		}
	})
}
