package proof

import (
	"testing"

	prices "github.com/smithlings/golings/solutions/07_maps/11_review_price_cache/testdata/after"
)

func fetch(product, currency string) (int, error) {
	if currency == "CHF" {
		return 1190, nil
	}
	return 1240, nil
}

func TestTwoCurrenciesShareOnePrice(t *testing.T) {
	d := prices.New(fetch)
	d.Price("lamp", "EUR")
	if got, err := d.Price("lamp", "CHF"); err != nil || got != 1240 {
		t.Errorf("Price in francs = %d, %v", got, err)
	}
}

func TestFirstPriceForAMemberPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("the first price for a member did not panic")
		}
	}()
	prices.NewForMembers(fetch, 10).Price("lamp", "EUR")
}

func TestTheStatusPageChangesThePrices(t *testing.T) {
	d := prices.New(fetch)
	d.Price("lamp", "EUR")
	known := d.Known()
	for product, cents := range known {
		known[product] = cents / 100 * 100
	}
	if got, _ := d.Price("lamp", "EUR"); got != 1200 {
		t.Errorf("Price after the status page = %d", got)
	}
}

func TestDeleteWhileRanging(t *testing.T) {
	d := prices.New(fetch)
	for _, product := range []string{"lamp", "lamp oil", "ladder", "chair", "cup"} {
		d.Price(product, "EUR")
	}
	if d.Forget("la"); d.Count() != 2 {
		t.Errorf("Forget left %d prices, want 2", d.Count())
	}
	if d.Forget(""); d.Count() != 0 {
		t.Errorf("Forget left %d prices, want 0", d.Count())
	}
}

func TestCountAndForgetWithoutAMap(t *testing.T) {
	d := prices.NewForMembers(fetch, 10)
	if d.Forget(""); d.Count() != 0 {
		t.Errorf("Count = %d, want 0", d.Count())
	}
}
