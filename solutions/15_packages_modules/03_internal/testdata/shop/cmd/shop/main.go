package main

import (
	"fmt"

	"example.com/shop/internal/discount"
	"example.com/shop/pricing"
)

func main() {
	fmt.Println(pricing.Format(discount.WithDiscount(4000, "SPRING10")))
}
