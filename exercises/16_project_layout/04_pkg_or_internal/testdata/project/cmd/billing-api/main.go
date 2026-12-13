// Command billing-api prints the configuration it would serve with.
package main

import (
	"fmt"

	"github.com/acme/billing/pkg/config"
	"github.com/acme/billing/pkg/invoices"
)

func main() {
	cfg := config.Load(map[string]string{"BILLING_ADDR": ":9090"})
	fmt.Printf("listening on %s, invoices due in %d days\n", cfg.Addr, invoices.DueDays)
}
