//go:build stage3

// Stage 3 of 3. The till now takes vouchers: an item with a negative unit
// price. Both formats must print negative amounts with a leading minus,
// "-2.50" and "-0.50", including a total that ends up below zero.
//
// Reference: three lines in formatCents, because both formats already printed every amount through it.

package stagedreceipt

import "testing"

func TestVouchers(t *testing.T) {
	items := []Item{
		{Name: "Mug", Qty: 1, Cents: 850},
		{Name: "Voucher", Qty: 1, Cents: -250},
		{Name: "Loyalty", Qty: 2, Cents: -25},
	}
	want := "1 x Mug  8.50\n1 x Voucher  -2.50\n2 x Loyalty  -0.50\nTotal  5.50\n"
	if got := Receipt(items); got != want {
		t.Errorf("Receipt =\n%s\nwant\n%s", got, want)
	}
	refund := []Item{{Name: "Refund", Qty: 1, Cents: -75}}
	wantCSV := "item,qty,amount\nRefund,1,-0.75\ntotal,,-0.75\n"
	if got := ReceiptCSV(refund); got != wantCSV {
		t.Errorf("ReceiptCSV =\n%s\nwant\n%s", got, wantCSV)
	}
}
