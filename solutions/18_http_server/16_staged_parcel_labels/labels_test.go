package labels

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// fakePost sells labels and writes down each one that it sold.
type fakePost struct {
	mu   sync.Mutex
	sold []string
}

func (p *fakePost) buy(_ context.Context, shop string, parcel Parcel) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sold = append(p.sold, fmt.Sprintf("%s to %s, %d g", shop, parcel.To, parcel.Grams))
	return fmt.Sprintf("L%d", len(p.sold)), nil
}

func (p *fakePost) list() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.sold)
}

func (p *fakePost) wantSold(t *testing.T, want ...string) {
	t.Helper()
	if got := p.list(); !slices.Equal(got, want) {
		t.Errorf("the post has sold\n%q, want\n%q", got, want)
	}
}

type gotAnswer struct {
	status int
	body   string
}

func sendOrder(h http.Handler, shop, key, body string) gotAnswer {
	r := httptest.NewRequest("POST", "/labels", strings.NewReader(body))
	r.Header.Set("Shop", shop)
	r.Header.Set("Idempotency-Key", key)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return gotAnswer{w.Code, strings.TrimSpace(w.Body.String())}
}

func parcelJSON(to string, grams int) string {
	return fmt.Sprintf(`{"to": %q, "grams": %d}`, to, grams)
}

// wantBought wants the answer to an order whose label has that number.
func wantBought(t *testing.T, a gotAnswer, number string) {
	t.Helper()
	var got map[string]string
	err := json.Unmarshal([]byte(a.body), &got)
	if a.status != http.StatusCreated || err != nil || len(got) != 1 || got["number"] != number {
		t.Errorf("got %d with %s, want 201 with the label %s", a.status, a.body, number)
	}
}

func TestRepeat(t *testing.T) {
	var p fakePost
	h := Routes(p.buy)
	first := sendOrder(h, "Teapot", "k1", parcelJSON("Ines", 500))
	wantBought(t, first, "L1")
	for range 2 {
		if got := sendOrder(h, "Teapot", "k1", parcelJSON("Ines", 500)); got != first {
			t.Errorf("the first answer was %v, and the repeat got %v", first, got)
		}
	}
	if got := sendOrder(h, "Teapot", "k1", "{\"grams\":500,\n\"to\":\"Ines\"}"); got != first {
		t.Errorf("the first answer was %v, and the same parcel in other JSON got %v", first, got)
	}
	p.wantSold(t, "Teapot to Ines, 500 g")
}

func TestAnotherKey(t *testing.T) {
	var p fakePost
	h := Routes(p.buy)
	wantBought(t, sendOrder(h, "Teapot", "k1", parcelJSON("Ines", 500)), "L1")
	wantBought(t, sendOrder(h, "Teapot", "k2", parcelJSON("Ines", 500)), "L2")
	p.wantSold(t, "Teapot to Ines, 500 g", "Teapot to Ines, 500 g")
}

func TestShopsDoNotShareKeys(t *testing.T) {
	for _, tt := range []struct{ shopA, keyA, shopB, keyB string }{
		{"Teapot", "k1", "Candle", "k1"},
		{"Shop1", "23", "Shop12", "3"},
		{"Tea", "Pot:1", "Tea:Pot", "1"},
		{"Tea", "Pot 1", "Tea Pot", "1"},
		{"Tea", "Pot/1", "Tea/Pot", "1"},
		{"Tea", "Pot-1", "Tea-Pot", "1"},
		{"Tea", "Pot|1", "Tea|Pot", "1"},
	} {
		var p fakePost
		h := Routes(p.buy)
		a := sendOrder(h, tt.shopA, tt.keyA, parcelJSON("Ines", 500))
		b := sendOrder(h, tt.shopB, tt.keyB, parcelJSON("Ines", 500))
		if sold := p.list(); a.status != 201 || b.status != 201 || a == b || len(sold) != 2 {
			t.Errorf("shop %q with the key %q got %v, and shop %q with the key %q got %v. The post has sold %q, want a label for each shop",
				tt.shopA, tt.keyA, a, tt.shopB, tt.keyB, b, sold)
		}
	}
}

func TestAnotherParcelWithTheKey(t *testing.T) {
	var p fakePost
	h := Routes(p.buy)
	first := sendOrder(h, "Teapot", "k1", parcelJSON("Ines", 500))
	for _, other := range []string{parcelJSON("Ines", 5000), parcelJSON("Bob", 500)} {
		if got := sendOrder(h, "Teapot", "k1", other); got.status != http.StatusUnprocessableEntity {
			t.Errorf("the key of a parcel to Ines with 500 g came with %s, and got %v, want the status 422", other, got)
		}
	}
	if got := sendOrder(h, "Teapot", "k1", parcelJSON("Ines", 500)); got != first {
		t.Errorf("the first answer was %v. After other parcels came with the key, the repeat got %v", first, got)
	}
	p.wantSold(t, "Teapot to Ines, 500 g")
}

func TestManyShops(t *testing.T) {
	var p fakePost
	h := Routes(p.buy)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			shop := fmt.Sprint("Shop", i)
			first := sendOrder(h, shop, "k1", parcelJSON("Ines", 500))
			if again := sendOrder(h, shop, "k1", parcelJSON("Ines", 500)); first.status != 201 || again != first {
				t.Errorf("%s got %v, and %v for the repeat, want the same label twice", shop, first, again)
			}
		})
	}
	wg.Wait()
	if n := len(p.list()); n != 20 {
		t.Errorf("20 shops ordered one label each, and the post has sold %d", n)
	}
}
