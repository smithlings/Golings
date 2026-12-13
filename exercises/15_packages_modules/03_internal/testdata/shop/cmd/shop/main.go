// Command shop prints the price of a basket.
package main

import (
	"fmt"

	"example.com/shop/pricing"
)

func main() {
	fmt.Println(pricing.WithDiscount(4000, "SPRING10"))
}
