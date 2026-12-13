// Command billing-api prints the configuration it would serve with.
package main

import (
	"fmt"

	"github.com/acme/billing/internal/config"
	"github.com/acme/billing/internal/invoices"
)

func main() {
	cfg := config.Load(map[string]string{"BILLING_ADDR": ":9090"})
	fmt.Printf("listening on %s, invoices due in %d days\n", cfg.Addr, invoices.DueDays)
}
