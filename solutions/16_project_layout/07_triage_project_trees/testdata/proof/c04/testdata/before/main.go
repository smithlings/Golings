package main

import "example.org/bakery/orders"

func main() {
	if err := orders.Place(orders.Order{Customer: "Ada", Items: []string{"roll"}}); err != nil {
		panic(err)
	}
}
