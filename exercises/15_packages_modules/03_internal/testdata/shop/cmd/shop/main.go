package main

import (
	"fmt"

	"example.com/shop/pricing"
)

func main() {
	fmt.Println(pricing.Format(pricing.WithDiscount(4000, "SPRING10")))
}
