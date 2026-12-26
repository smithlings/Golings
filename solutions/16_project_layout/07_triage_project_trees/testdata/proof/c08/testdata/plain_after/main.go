package main

import (
	"example.org/garage/customers"
	"example.org/garage/orders"
)

func main() {
	c := customers.New("Ada")
	println(orders.Title(orders.New(c, "brakes")))
}
