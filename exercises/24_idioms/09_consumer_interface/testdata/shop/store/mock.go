package store

import "context"

// MockStore is a Store for tests. Set the funcs a test needs.
type MockStore struct {
	GetCustomerFunc   func(ctx context.Context, id string) (Customer, error)
	SaveCustomerFunc  func(ctx context.Context, c Customer) error
	ListInvoicesFunc  func(ctx context.Context, customerID string) ([]Invoice, error)
	GetInvoiceFunc    func(ctx context.Context, id string) (Invoice, error)
	SaveInvoiceFunc   func(ctx context.Context, inv Invoice) error
	DeleteInvoiceFunc func(ctx context.Context, id string) error
	MarkPaidFunc      func(ctx context.Context, id string) error
	CloseFunc         func() error
}

func (m *MockStore) GetCustomer(ctx context.Context, id string) (Customer, error) {
	return m.GetCustomerFunc(ctx, id)
}

func (m *MockStore) SaveCustomer(ctx context.Context, c Customer) error {
	return m.SaveCustomerFunc(ctx, c)
}

func (m *MockStore) ListInvoices(ctx context.Context, customerID string) ([]Invoice, error) {
	return m.ListInvoicesFunc(ctx, customerID)
}

func (m *MockStore) GetInvoice(ctx context.Context, id string) (Invoice, error) {
	return m.GetInvoiceFunc(ctx, id)
}

func (m *MockStore) SaveInvoice(ctx context.Context, inv Invoice) error {
	return m.SaveInvoiceFunc(ctx, inv)
}

func (m *MockStore) DeleteInvoice(ctx context.Context, id string) error {
	return m.DeleteInvoiceFunc(ctx, id)
}

func (m *MockStore) MarkPaid(ctx context.Context, id string) error {
	return m.MarkPaidFunc(ctx, id)
}

func (m *MockStore) Close() error { return m.CloseFunc() }
