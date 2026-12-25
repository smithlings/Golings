package customers

// Customer is somebody who brings a car.
type Customer struct {
	ID   int
	Name string
}

// New returns a customer.
func New(name string) Customer { return Customer{ID: 1, Name: name} }
