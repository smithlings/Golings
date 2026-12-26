package paidtwice

import (
	"errors"
	"slices"
	"testing"
)

// fakeBank works as the manual in payments.txt says. next holds what happens to the next calls:
// "late" takes the money and does not answer, "down" does neither, "refused" refuses the card.
// After that all goes well.
type fakeBank struct {
	t     *testing.T
	next  []string
	calls int
	paid  []Payment
}

func (b *fakeBank) Pay(p Payment) error {
	b.calls++
	what := ""
	if len(b.next) > 0 {
		what, b.next = b.next[0], b.next[1:]
	}
	if what == "down" {
		return ErrNoAnswer
	}
	i := slices.IndexFunc(b.paid, func(old Payment) bool { return old.Number == p.Number })
	switch {
	case i >= 0 && b.paid[i].Cents != p.Cents:
		b.t.Errorf("payment %+v has the number of %+v", p, b.paid[i])
		return ErrRefused
	case i < 0 && what == "refused":
		return ErrRefused
	case i < 0:
		b.paid = append(b.paid, p)
	}
	if what == "late" {
		return ErrNoAnswer
	}
	return nil
}

func cartFor(card string, seats ...string) *Cart {
	c := &Cart{Card: card}
	for _, seat := range seats {
		c.Add(seat, 2900)
	}
	return c
}

func mustBuy(t *testing.T, s *Shop, c *Cart) Order {
	t.Helper()
	order, err := s.Checkout(c)
	if err != nil {
		t.Fatalf("Checkout(%s) = %v, want an order", c.Card, err)
	}
	return order
}

// wantPaid checks that the bank took the money for these orders and for nothing else, and that Orders
// has them.
func wantPaid(t *testing.T, s *Shop, b *fakeBank, orders ...Order) {
	t.Helper()
	if len(b.paid) != len(orders) {
		t.Errorf("the bank took money %d times, want %d: %+v", len(b.paid), len(orders), b.paid)
	}
	all := s.Orders()
	if len(all) != len(orders) {
		t.Errorf("Orders has %d orders, want %d: %+v", len(all), len(orders), all)
	}
	for _, o := range orders {
		if !slices.ContainsFunc(b.paid, func(p Payment) bool { return p.Number == o.Number }) {
			t.Errorf("order %+v is not among the payments at the bank: %+v", o, b.paid)
		}
		if !slices.ContainsFunc(all, func(a Order) bool { return a.Number == o.Number && slices.Equal(a.Seats, o.Seats) }) {
			t.Errorf("order %+v is not in Orders: %+v", o, all)
		}
	}
}

func TestQuietDay(t *testing.T) {
	bank := &fakeBank{t: t}
	shop := Open(bank)
	order := mustBuy(t, shop, cartFor("4417", "7/11", "7/12"))
	if order.Cents != 5800 || !slices.Equal(order.Seats, []string{"7/11", "7/12"}) {
		t.Errorf("Checkout = %+v, want two seats for 5800", order)
	}
	if bank.calls != 1 {
		t.Errorf("the bank was asked %d times, want 1", bank.calls)
	}
	wantPaid(t, shop, bank, order)
	if _, err := shop.Checkout(cartFor("4417")); err == nil {
		t.Error("Checkout of an empty cart: no error")
	}
}

// Thursday, 19:02.
func TestAnswerComesTooLate(t *testing.T) {
	bank := &fakeBank{t: t, next: []string{"late"}}
	shop := Open(bank)
	wantPaid(t, shop, bank, mustBuy(t, shop, cartFor("4417", "7/11", "7/12")))
}

func TestPaymentDoesNotArrive(t *testing.T) {
	bank := &fakeBank{t: t, next: []string{"down", "down"}}
	shop := Open(bank)
	wantPaid(t, shop, bank, mustBuy(t, shop, cartFor("4417", "7/11")))
	if bank.calls != 3 {
		t.Errorf("the bank was asked %d times, want 3", bank.calls)
	}
}

// Friday, 20:13. Others buy while the customer reads the message.
func TestCustomerTriesAgain(t *testing.T) {
	bank := &fakeBank{t: t, next: []string{"late", "down", "down"}}
	shop := Open(bank)
	cart := cartFor("0932", "2/4")
	if _, err := shop.Checkout(cart); !errors.Is(err, ErrNoAnswer) {
		t.Fatalf("Checkout = %v, want ErrNoAnswer", err)
	}
	if bank.calls != 3 {
		t.Errorf("the bank was asked %d times, want 3", bank.calls)
	}
	if n := len(shop.Orders()); n != 0 {
		t.Errorf("Orders has %d orders before the bank has said yes, want none", n)
	}
	other := mustBuy(t, shop, cartFor("5120", "9/1"))
	wantPaid(t, shop, bank, other, mustBuy(t, shop, cart))
}

// The customer does not trust the first card any more. If it has paid, the second must not pay too.
func TestAnotherCardAfterNoAnswer(t *testing.T) {
	for _, tt := range []struct {
		name     string
		next     []string
		wantCard string
	}{
		{"the first card has paid", []string{"late", "down", "down"}, "0932"},
		{"no card has paid", []string{"down", "down", "down"}, "8080"},
		{"the second card is slow too", []string{"down", "down", "late", "down", "down", "late"}, "0932"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bank := &fakeBank{t: t, next: tt.next}
			shop := Open(bank)
			cart := cartFor("0932", "2/4")
			if _, err := shop.Checkout(cart); !errors.Is(err, ErrNoAnswer) {
				t.Fatalf("Checkout = %v, want ErrNoAnswer", err)
			}
			cart.Card = "8080"
			order, err := shop.Checkout(cart)
			if errors.Is(err, ErrNoAnswer) { // and he presses once more
				order, err = shop.Checkout(cart)
			}
			if err != nil {
				t.Fatalf("Checkout with another card = %v, want an order", err)
			}
			wantPaid(t, shop, bank, order)
			if len(bank.paid) > 0 && bank.paid[0].Card != tt.wantCard {
				t.Errorf("paid with card %s, want %s", bank.paid[0].Card, tt.wantCard)
			}
		})
	}
}

func TestPayPressedOnceMore(t *testing.T) {
	bank := &fakeBank{t: t}
	shop := Open(bank)
	cart := cartFor("4417", "7/11")
	first := mustBuy(t, shop, cart)
	if again := mustBuy(t, shop, cart); again.Number != first.Number {
		t.Errorf("the second Checkout of a cart has the number %d, want %d as before", again.Number, first.Number)
	}
	wantPaid(t, shop, bank, first)
}

func TestRefusedCard(t *testing.T) {
	bank := &fakeBank{t: t, next: []string{"down", "refused"}}
	shop := Open(bank)
	cart := cartFor("4417", "7/11")
	if _, err := shop.Checkout(cart); !errors.Is(err, ErrRefused) {
		t.Fatalf("Checkout = %v, want ErrRefused", err)
	}
	if bank.calls != 2 {
		t.Errorf("the bank was asked %d times, want 2: once without an answer, once refused", bank.calls)
	}
	cart.Card = "8080"
	order := mustBuy(t, shop, cart)
	wantPaid(t, shop, bank, order)
	if len(bank.paid) == 1 && bank.paid[0].Card != "8080" {
		t.Errorf("paid with card %s, want 8080", bank.paid[0].Card)
	}
}

// A teacher buys the same seat for two evenings, one right after the other.
func TestTwoCartsWithTheSameCard(t *testing.T) {
	bank := &fakeBank{t: t, next: []string{"late"}}
	shop := Open(bank)
	first := mustBuy(t, shop, cartFor("4417", "7/11"))
	second := mustBuy(t, shop, cartFor("4417", "7/11"))
	if first.Number == second.Number {
		t.Errorf("two carts have the number %d, want one each", first.Number)
	}
	wantPaid(t, shop, bank, first, second)
}
