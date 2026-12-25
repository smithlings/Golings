package orders

import "example.org/garage/customers"

// Order is work on one car.
type Order struct {
	Customer customers.Customer
	Work     string
}

// New returns an order for c.
func New(c customers.Customer, work string) Order { return Order{Customer: c, Work: work} }

// Title names an order in the list.
func Title(o Order) string { return o.Customer.Name + ": " + o.Work }
