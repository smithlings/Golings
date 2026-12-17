package billing

import (
	"context"
	"errors"
	"testing"

	"example.com/shop/store"
)

var errDown = errors.New("database down")

type fakeStore struct {
	customers map[string]store.Customer
	invoices  []store.Invoice
	err       error
}

func (f *fakeStore) GetCustomer(ctx context.Context, id string) (store.Customer, error) {
	c, ok := f.customers[id]
	if !ok {
		return store.Customer{}, store.ErrNotFound
	}
	return c, nil
}

func (f *fakeStore) ListInvoices(ctx context.Context, customerID string) ([]store.Invoice, error) {
	return f.invoices, f.err
}

func (f *fakeStore) SaveCustomer(ctx context.Context, c store.Customer) error {
	panic("billing does not save customers")
}

func (f *fakeStore) GetInvoice(ctx context.Context, id string) (store.Invoice, error) {
	panic("billing does not get invoices")
}

func (f *fakeStore) SaveInvoice(ctx context.Context, inv store.Invoice) error {
	panic("billing does not save invoices")
}

func (f *fakeStore) DeleteInvoice(ctx context.Context, id string) error {
	panic("billing does not delete invoices")
}

func (f *fakeStore) MarkPaid(ctx context.Context, id string) error {
	panic("billing does not mark invoices paid")
}

func (f *fakeStore) Close() error { panic("billing does not close the store") }

func TestOutstanding(t *testing.T) {
	f := &fakeStore{invoices: []store.Invoice{
		{ID: "INV-1", Cents: 1200},
		{ID: "INV-2", Cents: 800, Paid: true},
		{ID: "INV-3", Cents: 250},
	}}
	got, err := Outstanding(t.Context(), f, "c1")
	if err != nil || got != 1450 {
		t.Errorf("Outstanding = %d, %v; want 1450, nil", got, err)
	}
	if _, err := Outstanding(t.Context(), &fakeStore{err: errDown}, "c1"); !errors.Is(err, errDown) {
		t.Errorf("Outstanding error = %v, want one wrapping %v", err, errDown)
	}
}

func TestReminder(t *testing.T) {
	f := &fakeStore{
		customers: map[string]store.Customer{"c1": {ID: "c1", Email: "ana@example.com"}},
		invoices:  []store.Invoice{{ID: "INV-1", Cents: 300}},
	}
	email, owed, err := Reminder(t.Context(), f, "c1")
	if err != nil || email != "ana@example.com" || owed != 300 {
		t.Errorf("Reminder = %q, %d, %v; want ana@example.com, 300, nil", email, owed, err)
	}
	if _, _, err := Reminder(t.Context(), f, "c9"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Reminder for unknown customer: error = %v, want store.ErrNotFound", err)
	}
	email, _, err = Reminder(t.Context(), &fakeStore{}, "c1")
	if err != nil || email != "" {
		t.Errorf("Reminder with nothing owed = %q, %v; want \"\", nil", email, err)
	}
}
