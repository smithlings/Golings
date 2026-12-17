// Package email writes the subject lines of order emails.
package email

import (
	"fmt"

	"example.com/shop/money"
)

// Confirmation is the subject of the order confirmation.
func Confirmation(order string, total int64, currency string) string {
	return fmt.Sprintf("Order %s confirmed: %s", order, money.Cents(total, currency))
}

// Refund is the subject of a refund email.
func Refund(order string, amount int64, currency string) string {
	return fmt.Sprintf("Refund of %s for order %s", money.Cents(amount, currency), order)
}

// PriceDrop is the subject of a wishlist alert.
func PriceDrop(product string, was, now int64, currency string) string {
	return fmt.Sprintf("%s is now %s (was %s)", product, money.Cents(now, currency), money.Cents(was, currency))
}

// Abandoned is the subject of the abandoned cart email.
func Abandoned(total int64, currency string) string {
	return "You left " + money.Cents(total, currency) + " in your cart"
}

// Points is the subject of the loyalty points email.
func Points(points int64) string {
	return fmt.Sprintf("You have %d points, worth %s", points, money.Cents(points*5, "EUR"))
}

// GiftCard is the subject of a gift card email.
func GiftCard(from string, amount int64, currency string) string {
	return from + " sent you a gift card for " + money.Cents(amount, currency)
}
