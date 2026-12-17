//go:build stage2

// Stage 2 of 3. Accounts want the same receipts as CSV for their import.
// Add ReceiptCSV(items []Item) string: a header row "item,qty,amount", one
// row per item with the same amounts as Receipt, and a last row
// "total,,<amount>". Names in this shop never contain commas.
//
// Reference: one new function, because its stage 1 already formatted amounts in one helper it could reuse.

package stagedreceipt

import "testing"

func TestReceiptCSV(t *testing.T) {
	items := []Item{
		{Name: "Green tea", Qty: 2, Cents: 150},
		{Name: "Mug", Qty: 1, Cents: 850},
	}
	want := "item,qty,amount\nGreen tea,2,3.00\nMug,1,8.50\ntotal,,11.50\n"
	if got := ReceiptCSV(items); got != want {
		t.Errorf("ReceiptCSV =\n%s\nwant\n%s", got, want)
	}
}
