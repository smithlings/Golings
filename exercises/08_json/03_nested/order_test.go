package order

import "testing"

const input = `{
	"id": "ord-1009",
	"customer": {"name": "Ada Lovelace", "email": "ada@example.com"},
	"items": [
		{"sku": "KB-01", "qty": 2, "price_cents": 4999},
		{"sku": "MS-07", "qty": 1, "price_cents": 2599}
	]
}`

func TestDecode(t *testing.T) {
	o, err := Decode([]byte(input))
	if err != nil {
		t.Fatalf("Decode returned %v", err)
	}
	if o.Customer.Email != "ada@example.com" {
		t.Errorf("Customer.Email = %q, want %q", o.Customer.Email, "ada@example.com")
	}
	if len(o.Items) != 2 || o.Items[1].SKU != "MS-07" {
		t.Fatalf("Items = %+v, want two items, the second with SKU MS-07", o.Items)
	}
	if got := TotalCents(o); got != 12597 {
		t.Errorf("TotalCents = %d, want 2*4999 + 2599 = 12597", got)
	}
}
