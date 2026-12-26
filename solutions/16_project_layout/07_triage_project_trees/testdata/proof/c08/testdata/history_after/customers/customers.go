package customers

import "example.org/garage/orders"

// Customer is somebody who brings a car.
type Customer struct {
	ID   int
	Name string
}

// New returns a customer.
func New(name string) Customer { return Customer{ID: 1, Name: name} }

// LastWork returns what was done for a customer the last time.
func LastWork(done []orders.Order) string { return done[len(done)-1].Work }
