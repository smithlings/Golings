// Wrong: all three packages are internal. Accounting is refused, although it is the one team that needs something from billing.

// Command accounting books the invoices that billing sends. It belongs to
// another team.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/acme/billing/internal/events"
)

// message is what comes out of the queue.
const message = `{"number":"2026-0042","cents":119000,"due":"2026-10-30"}`

func main() {
	var sent events.InvoiceSent
	if err := json.Unmarshal([]byte(message), &sent); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("invoice %s: %d cents until %s\n", sent.Number, sent.Cents, sent.Due)
}
