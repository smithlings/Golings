package c08

import (
	"context"
	"fmt"
)

func (c *Client) SendReport(ctx context.Context, day, report string) error {
	var err error
	for range 3 {
		if err = c.send(ctx, "PUT", "/reports/"+day, report); err == nil {
			return nil
		}
	}
	return fmt.Errorf("report for %s: %w", day, err)
}
