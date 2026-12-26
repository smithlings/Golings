// Wrong: the packages moved up to the root of the module, and every other module can still import all of them.

// Package invoices holds the billing rules.
package invoices

import (
	"time"

	"github.com/acme/billing/events"
)

// DueDays is how long a customer has to pay.
const DueDays = 30

// Send returns the message for an invoice that goes out on day.
func Send(number string, cents int, day time.Time) events.InvoiceSent {
	return events.InvoiceSent{
		Number: number,
		Cents:  cents,
		Due:    day.AddDate(0, 0, DueDays).Format(time.DateOnly),
	}
}
