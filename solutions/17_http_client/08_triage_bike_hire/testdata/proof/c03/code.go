package c03

import (
	"context"
	"fmt"
)

func (c *Client) Charge(ctx context.Context, hire string, cents int) error {
	body := fmt.Sprintf(`{"hire": %q, "cents": %d}`, hire, cents)
	var err error
	for range 3 {
		if err = c.send(ctx, "POST", "/charges", body); err == nil {
			return nil
		}
	}
	return fmt.Errorf("charge for hire %s: %w", hire, err)
}
