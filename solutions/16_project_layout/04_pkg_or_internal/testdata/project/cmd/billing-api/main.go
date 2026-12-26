// Command billing-api prints the configuration it would serve with, and a
// message as it would send it.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/acme/billing/internal/config"
	"github.com/acme/billing/internal/invoices"
)

func main() {
	cfg := config.Load(map[string]string{"BILLING_ADDR": ":9090"})
	fmt.Printf("listening on %s, invoices due in %d days\n", cfg.Addr, invoices.DueDays)

	sent := invoices.Send("2026-0042", 119000, time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC))
	if err := json.NewEncoder(os.Stdout).Encode(sent); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
