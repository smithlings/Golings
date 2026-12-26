// Wrong: the customer waits longer, and the wrong price comes later.

package latequote

import (
	"context"
	"fmt"
	"time"
)

// patience is how long a customer waits for a price.
const patience = 30 * time.Second

// Till is one till of the shop.
type Till struct {
	Desk *Desk
}

// Scan asks for the price of a product and returns the line for the screen.
func (t Till) Scan(ctx context.Context, product string) string {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	cents, err := t.Desk.Ask(ctx, product)
	if err != nil {
		return product + " ?"
	}
	return fmt.Sprintf("%s %d.%02d", product, cents/100, cents%100)
}
