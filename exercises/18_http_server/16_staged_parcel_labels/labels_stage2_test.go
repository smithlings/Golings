//go:build stage2

// Stage 2 of 2. Since stage 1 fewer labels are paid twice, but some still are. The post is
// slow in the evening. The program of a shop waits three seconds and sends the order again,
// while the first one is still being bought. And sometimes the post sells nothing at all.
//
//   - Repeats that come while the label is being bought do not buy another one. Each gets
//     the answer of the first order, or a 409, which means: try again later.
//   - Meanwhile all other orders go on, from other shops and from the same one.
//   - If the shop hangs up while its label is being bought, the sale goes on. The same order,
//     sent again, gets that label. The context of a request ends when its shop hangs up, so
//     the sale needs another one, with a time limit of its own of at least 10 seconds.
//   - If that time runs out, nobody knows whether the post has sold the label. So the key
//     stays taken, and nothing is bought for it again. From then on the order and its repeats
//     get a 504: the post did not answer in time. A 409 would say that a later try can help.
//   - After any other error from Buy the key is free again, and the same order can be sent once
//     more. It still buys one label only, however many repeats were waiting or come just then.
//
// Behind each 504 is an order that somebody now has to look at by hand and clear up with the
// post. That is the price for never paying twice. With a real post, other errors can leave
// the same doubt.

package labels

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// slowFakePost sells through fakePost, but each sale waits until the test lets it go on.
type slowFakePost struct {
	fakePost
	began chan string     // gets the shop when a sale begins
	goOn  chan error      // the sale fails with this error, or goes through with nil
	ended <-chan struct{} // the test is over
}

func newSlowFakePost(t *testing.T) *slowFakePost {
	return &slowFakePost{began: make(chan string, 100), goOn: make(chan error), ended: t.Context().Done()}
}

func (p *slowFakePost) buy(ctx context.Context, shop string, parcel Parcel) (string, error) {
	p.began <- shop
	select {
	case err := <-p.goOn:
		if err != nil {
			return "", err
		}
	case <-ctx.Done():
	case <-p.ended:
		return "", errors.New("the test is over")
	}
	if ctx.Err() != nil {
		p.fakePost.buy(ctx, shop, parcel) // the post sold it, and nobody has heard the number
		return "", ctx.Err()
	}
	return p.fakePost.buy(ctx, shop, parcel)
}

// waitForSale waits until a sale has begun. A correct server needs a moment for that,
// and the long time is only for one that never gets there.
func (p *slowFakePost) waitForSale(t *testing.T, what string) {
	t.Helper()
	select {
	case <-p.began:
	case <-time.After(10 * time.Second):
		t.Fatalf("%s did not reach the post in 10 seconds", what)
	}
}

func waitForAnswer(t *testing.T, from <-chan gotAnswer, what string) gotAnswer {
	t.Helper()
	select {
	case a := <-from:
		return a
	case <-time.After(10 * time.Second):
		t.Fatalf("%s got no answer in 10 seconds", what)
		panic("not reached")
	}
}

// watchedOrder tells when the server has read the order to its end.
type watchedOrder struct {
	*strings.Reader
	read *atomic.Int32
}

func (b watchedOrder) Read(p []byte) (int, error) {
	before := b.Len()
	n, err := b.Reader.Read(p)
	if before > 0 && b.Len() == 0 {
		b.read.Add(1)
	}
	return n, err
}

// sendAll sends the same order n times at once. It returns when each of them has an answer,
// has begun a sale, or has had time enough to find out that it must wait.
func (p *slowFakePost) sendAll(ctx context.Context, h http.Handler, n int, shop, key, body string) <-chan gotAnswer {
	answers := make(chan gotAnswer, n)
	var read atomic.Int32
	for range n {
		go func() {
			r := httptest.NewRequest("POST", "/labels", watchedOrder{strings.NewReader(body), &read}).WithContext(ctx)
			r.Header.Set("Shop", shop)
			r.Header.Set("Idempotency-Key", key)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			answers <- gotAnswer{w.Code, strings.TrimSpace(w.Body.String())}
		}()
	}
	for start := time.Now(); time.Since(start) < 10*time.Second; time.Sleep(time.Millisecond) {
		if len(answers)+len(p.began) >= n {
			return answers
		}
		if int(read.Load()) == n {
			break
		}
	}
	// Those that wait cannot be seen from here. This pause is for the ones that do not
	// wait and should: a correct server passes with any pause.
	time.Sleep(50 * time.Millisecond)
	return answers
}

func TestRepeatsMeanwhile(t *testing.T) {
	p := newSlowFakePost(t)
	h := Routes(p.buy)
	first := p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Ines", 500))
	p.waitForSale(t, "the first order")
	repeats := p.sendAll(t.Context(), h, 3, "Teapot", "k1", parcelJSON("Ines", 500))
	if n := len(p.began); n > 0 {
		t.Fatalf("three repeats came while the label was being bought, and %d of them went to the post too", n)
	}
	p.goOn <- nil
	a := waitForAnswer(t, first, "the first order")
	wantBought(t, a, "L1")
	for range 3 {
		if got := waitForAnswer(t, repeats, "a repeat"); got != a && got.status != http.StatusConflict {
			t.Errorf("the first answer was %v, and a repeat that came meanwhile got %v, want the same or a 409", a, got)
		}
	}
	if got := waitForAnswer(t, p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Ines", 500)), "a later repeat"); got != a {
		t.Errorf("the first answer was %v, and a later repeat got %v", a, got)
	}
	p.wantSold(t, "Teapot to Ines, 500 g")
}

func TestAnotherParcelMeanwhile(t *testing.T) {
	p := newSlowFakePost(t)
	h := Routes(p.buy)
	first := p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Ines", 500))
	p.waitForSale(t, "the first order")
	others := p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Bob", 500))
	if len(p.began) > 0 {
		t.Fatal("a parcel to Bob came with the key of one to Ines that was being bought, and it went to the post too")
	}
	p.goOn <- nil
	a := waitForAnswer(t, first, "the first order")
	wantBought(t, a, "L1")
	if got := waitForAnswer(t, others, "the other parcel"); got.status != http.StatusUnprocessableEntity && got.status != http.StatusConflict {
		t.Errorf("a parcel to Bob came with the key of one to Ines that was being bought, and got %v, want the status 422 or 409", got)
	}
	p.wantSold(t, "Teapot to Ines, 500 g")
}

func TestOthersGoOn(t *testing.T) {
	p := newSlowFakePost(t)
	h := Routes(p.buy)
	p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Ines", 500))
	p.waitForSale(t, "the first order")
	p.sendAll(t.Context(), h, 1, "Candle", "k1", parcelJSON("Ines", 500))
	p.waitForSale(t, "the order of another shop, while the first label was being bought,")
	p.sendAll(t.Context(), h, 1, "Teapot", "k2", parcelJSON("Ines", 500))
	p.waitForSale(t, "another order of the same shop, while the first label was being bought,")
}

func TestShopHangsUp(t *testing.T) {
	p := newSlowFakePost(t)
	h := Routes(p.buy)
	ctx, hangUp := context.WithCancel(t.Context())
	defer hangUp()
	first := p.sendAll(ctx, h, 1, "Teapot", "k1", parcelJSON("Ines", 500))
	p.waitForSale(t, "the first order")
	hangUp()
	close(p.goOn) // from here on the post sells

	for _, when := range []string{"at once", "after the sale"} {
		got := sendOrder(h, "Teapot", "k1", parcelJSON("Ines", 500))
		for start := time.Now(); got.status == http.StatusConflict && time.Since(start) < 10*time.Second; {
			time.Sleep(time.Millisecond)
			got = sendOrder(h, "Teapot", "k1", parcelJSON("Ines", 500))
		}
		if n := len(p.list()); n != 1 || got.status != http.StatusCreated {
			t.Fatalf("the shop hung up while its label was being bought, and sent the order again %s. It got %v, and the post has sold %d labels, want the status 201 and 1 label", when, got, n)
		}
		wantBought(t, got, "L1")
		if when == "at once" {
			waitForAnswer(t, first, "the first order") // the server is done with it now
		}
	}
}

// In the bubble of synctest the clock jumps to the end of the time limit, so nobody waits.
// The clock stands still while a goroutine waits for a sync.Mutex. So if this test hangs, let
// the repeats wait on a channel, not on a mutex that is held during the sale.
func TestPostIsTooSlow(t *testing.T) {
	answered := false
	defer func() {
		// synctest panics if a goroutine waits for ever. One of the server may, an order may not.
		if recover() != nil && !answered {
			t.Fatal("the time ran out, and the order or a repeat of it never got an answer")
		}
	}()
	synctest.Test(t, func(t *testing.T) {
		defer func() { answered = true }()
		var asked atomic.Int32
		var tooShort atomic.Bool
		h := Routes(func(ctx context.Context, _ string, _ Parcel) (string, error) {
			asked.Add(1)
			if end, ok := ctx.Deadline(); !ok || time.Until(end) < 10*time.Second {
				tooShort.Store(true)
				return "", errors.New("closed")
			}
			<-ctx.Done()
			return "", fmt.Errorf("ask the post: %w", ctx.Err())
		})
		for _, what := range []string{"the order", "a repeat", "one more repeat"} {
			got := sendOrder(h, "Teapot", "k1", parcelJSON("Ines", 500))
			if tooShort.Load() {
				t.Fatal("the context that Buy got has no time limit, or one of less than 10 seconds")
			}
			if n := asked.Load(); n != 1 {
				t.Fatalf("the time ran out, so the post may have sold the label, and %s went to the post again", what)
			}
			if got.status != http.StatusGatewayTimeout {
				t.Errorf("the time ran out, so nobody knows whether the label was sold, and %s got %v, want the status 504", what, got)
			}
		}
	})
}

func TestPostFails(t *testing.T) {
	p := newSlowFakePost(t)
	h := Routes(p.buy)
	for range 2 {
		first := p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Ines", 500))
		p.waitForSale(t, "an order whose label the post had not sold")
		p.goOn <- errors.New("closed")
		if got := waitForAnswer(t, first, "the order"); got.status != http.StatusBadGateway {
			t.Errorf("the post sold nothing, and the order got %v, want the status 502", got)
		}
	}
	again := p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Ines", 500))
	p.waitForSale(t, "an order whose label the post had not sold")
	p.goOn <- nil
	wantBought(t, waitForAnswer(t, again, "the order"), "L1")
	p.wantSold(t, "Teapot to Ines, 500 g")
}

func TestPostFailsWhileRepeatsWait(t *testing.T) {
	p := newSlowFakePost(t)
	h := Routes(p.buy)
	first := p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Ines", 500))
	p.waitForSale(t, "the first order")
	repeats := p.sendAll(t.Context(), h, 3, "Teapot", "k1", parcelJSON("Ines", 500))
	if n := len(p.began); n > 0 {
		t.Fatalf("three repeats came while the label was being bought, and %d of them went to the post too", n)
	}
	p.goOn <- errors.New("closed")
	waitForAnswer(t, first, "the first order")

	// From here on the post sells. A repeat that has waited may try again or not.
	close(p.goOn)
	for range 3 {
		got := waitForAnswer(t, repeats, "a repeat")
		if got.status != http.StatusCreated && got.status != http.StatusBadGateway && got.status != http.StatusConflict {
			t.Errorf("the post sold nothing to the first order, and a repeat that came meanwhile got %v, want the status 201, 502 or 409", got)
		}
	}
	wantBought(t, waitForAnswer(t, p.sendAll(t.Context(), h, 1, "Teapot", "k1", parcelJSON("Ines", 500)), "a later repeat"), "L1")
	p.wantSold(t, "Teapot to Ines, 500 g")
}

// Here the repeats of a shop do what its program does: when the order fails, they send it
// again at once. Whether two of them get in each other's way is a matter of chance, so many
// shops do it.
func TestRepeatsTryAgain(t *testing.T) {
	const shops, repeats = 100, 5
	var mu sync.Mutex
	sales := map[string]int{} // how often the post was asked, for each shop
	began := make(chan struct{}, shops)
	fail := make(chan struct{})
	h := Routes(func(_ context.Context, shop string, _ Parcel) (string, error) {
		mu.Lock()
		sales[shop]++
		n := sales[shop]
		mu.Unlock()
		if n > 1 {
			return fmt.Sprint("L", n), nil
		}
		began <- struct{}{}
		<-fail
		return "", errors.New("closed")
	})
	var stop atomic.Bool
	order := func(shop string) {
		for try := 1; !stop.Load(); try++ {
			if sendOrder(h, shop, "k1", parcelJSON("Ines", 500)).status == http.StatusCreated {
				return
			}
			if try > 3 {
				time.Sleep(time.Millisecond)
			}
		}
	}
	var wg sync.WaitGroup
	defer wg.Wait()
	late := time.AfterFunc(20*time.Second, func() { stop.Store(true) })
	defer late.Stop()

	for i := range shops {
		wg.Go(func() { order(fmt.Sprint("Shop", i)) })
	}
	for i := range shops {
		select {
		case <-began:
		case <-time.After(10 * time.Second):
			stop.Store(true)
			close(fail)
			t.Fatalf("%d shops ordered at once, and only %d orders reached the post in 10 seconds", shops, i)
		}
	}
	for i := range shops * repeats {
		wg.Go(func() { order(fmt.Sprint("Shop", i%shops)) })
	}
	time.Sleep(50 * time.Millisecond) // gives the repeats time to wait. A correct server passes without it.
	close(fail)
	wg.Wait()
	if stop.Load() {
		t.Fatal("the first order of each shop failed, and after 20 seconds of new tries some shops still have no label")
	}
	twice := 0
	for i := range shops {
		shop := fmt.Sprint("Shop", i)
		order(shop)
		if sales[shop] != 2 { // the one that failed, and the one that did not
			twice++
		}
	}
	if twice > 0 {
		t.Errorf("the first order failed, and the repeats that had waited sent it again. %d of %d shops paid for more than one label", twice, shops)
	}
}
