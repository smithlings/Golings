// Package billing works out what customers owe.
package billing

import (
	"context"
	"fmt"

	"example.com/shop/store"
)

// Outstanding returns the cents customerID owes on unpaid invoices.
func Outstanding(ctx context.Context, s store.Store, customerID string) (int, error) {
	invoices, err := s.ListInvoices(ctx, customerID)
	if err != nil {
		return 0, fmt.Errorf("outstanding for %s: %w", customerID, err)
	}
	total := 0
	for _, inv := range invoices {
		if !inv.Paid {
			total += inv.Cents
		}
	}
	return total, nil
}

// Reminder returns the address to email and the amount, or "" when the
// customer owes nothing.
func Reminder(ctx context.Context, s store.Store, customerID string) (string, int, error) {
	owed, err := Outstanding(ctx, s, customerID)
	if err != nil || owed == 0 {
		return "", 0, err
	}
	c, err := s.GetCustomer(ctx, customerID)
	if err != nil {
		return "", 0, fmt.Errorf("reminder for %s: %w", customerID, err)
	}
	return c.Email, owed, nil
}
