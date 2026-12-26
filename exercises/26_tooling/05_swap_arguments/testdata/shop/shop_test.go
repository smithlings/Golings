package shop_test

import (
	"testing"

	"example.com/shop/checkout"
	"example.com/shop/email"
	"example.com/shop/invoice"
)

func TestOutputUnchanged(t *testing.T) {
	inv := invoice.Invoice{Number: "INV-7", Currency: "EUR", Lines: []invoice.Line{{Name: "Mug", Price: 1250, Qty: 2}}, Discount: 500, TaxRate: 20}
	c := checkout.Cart{Currency: "EUR", Items: map[string]int64{"Mug": 1250}, Voucher: 3000}
	tests := []struct{ got, want string }{
		{invoice.Render(inv), "Invoice INV-7\nMug            2 x 12.50 EUR = 25.00 EUR\nSubtotal: 25.00 EUR\nDiscount: -5.00 EUR\nNet: 20.00 EUR\nTax (20%): 4.00 EUR\nShipping: free (was 4.99 EUR)\nTotal: 24.00 EUR\n"},
		{invoice.Reminder(inv, 2400, 1000), "Invoice INV-7: 14.00 EUR of 24.00 EUR is still open."},
		{checkout.Banner(5000, 3999), "Spend 10.01 EUR more for free shipping (orders over 50.00 EUR)"},
		{checkout.Voucher(c, 2500), "Voucher worth 30.00 EUR, 5.00 EUR will be lost"},
		{checkout.Sale(c, "Mug", 20), "10.00 EUR (was 12.50 EUR, save 2.50 EUR)"},
		{checkout.Instalments(1000, 3, "USD"), "2 x 3.33 USD, then 3.34 USD"},
		{email.PriceDrop("Mug", 1250, 999, "EUR"), "Mug is now 9.99 EUR (was 12.50 EUR)"},
		{email.Points(40), "You have 40 points, worth 2.00 EUR"},
	}
	for _, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
}
