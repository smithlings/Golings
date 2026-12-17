// Command shop prints what one customer still owes.
package main

import (
	"context"
	"fmt"
	"log"

	"example.com/shop/billing"
	"example.com/shop/store"
)

func main() {
	ctx := context.Background()
	s := store.NewStore()
	defer s.Close()
	if err := s.SaveInvoice(ctx, store.Invoice{ID: "INV-1", CustomerID: "c1", Cents: 1200}); err != nil {
		log.Fatal(err)
	}
	if err := s.SaveInvoice(ctx, store.Invoice{ID: "INV-2", CustomerID: "c1", Cents: 800, Paid: true}); err != nil {
		log.Fatal(err)
	}
	owed, err := billing.Outstanding(ctx, s, "c1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(owed)
}
