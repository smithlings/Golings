package c09

import (
	"context"
	"fmt"

	bakery "github.com/smithlings/golings/solutions/27_beyond_rest/04_old_client"
)

func PriceLine(ctx context.Context, server bakery.BakeryClient, bread string, count int32) (string, error) {
	reply, err := server.Order(ctx, &bakery.OrderRequest{Product: bread, Count: count})
	if err != nil {
		return "", err
	}
	if reply.GetPriceCents() == 0 {
		return "Free today!", nil
	}
	return fmt.Sprintf("%.2f euros", float64(reply.GetPriceCents())/100), nil
}
