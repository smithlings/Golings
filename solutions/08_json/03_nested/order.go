// A JSON object inside an object decodes into a struct field of struct type,
// and a JSON array decodes into a slice. Build the Go types to mirror the
// shape of the data.
//
// Done when: Decode fills the Order's Customer (type Customer) and Items
// (type []Item) from the JSON in the test, and TotalCents adds up
// qty * price_cents over every item.
package order

import "encoding/json"

type Customer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Item struct {
	SKU        string `json:"sku"`
	Qty        int    `json:"qty"`
	PriceCents int    `json:"price_cents"`
}

type Order struct {
	ID       string   `json:"id"`
	Customer Customer `json:"customer"`
	Items    []Item   `json:"items"`
}

func Decode(data []byte) (Order, error) {
	var o Order
	err := json.Unmarshal(data, &o)
	return o, err
}

func TotalCents(o Order) int {
	total := 0
	for _, item := range o.Items {
		total += item.Qty * item.PriceCents
	}
	return total
}
