package mail

import (
	"fmt"

	"example.org/bakery/orders"
)

func Receipt(o orders.Order) string {
	return fmt.Sprintf("To %s: %d items", o.Customer, len(o.Items))
}
