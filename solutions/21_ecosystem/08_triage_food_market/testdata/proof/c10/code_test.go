package c10

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaceOrder(t *testing.T) {
	shop := startShop(t)
	orders := make(chan Order)
	go func() {
		order, err := shop.Place("six eggs")
		require.NoError(t, err)
		orders <- order
	}()

	order := <-orders
	assert.Equal(t, "six eggs", order.Article)
	assert.False(t, order.Paid)
}
