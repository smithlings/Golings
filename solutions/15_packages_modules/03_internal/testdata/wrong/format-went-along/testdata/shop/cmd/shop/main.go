package main

import (
	"fmt"

	"example.com/shop/internal/discount"
)

func main() {
	fmt.Println(discount.Format(discount.WithDiscount(4000, "SPRING10")))
}
