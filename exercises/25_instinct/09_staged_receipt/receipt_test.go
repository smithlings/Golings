package stagedreceipt

import "testing"

func TestReceipt(t *testing.T) {
	items := []Item{
		{Name: "Green tea", Qty: 2, Cents: 150},
		{Name: "Mug", Qty: 1, Cents: 850},
		{Name: "Biscuits", Qty: 3, Cents: 5},
	}
	want := "2 x Green tea  3.00\n1 x Mug  8.50\n3 x Biscuits  0.15\nTotal  11.65\n"
	if got := Receipt(items); got != want {
		t.Errorf("Receipt =\n%s\nwant\n%s", got, want)
	}
	if got, want := Receipt(nil), "Total  0.00\n"; got != want {
		t.Errorf("Receipt(nil) = %q, want %q", got, want)
	}
}
