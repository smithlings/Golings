package customers

import "example.org/garage/models"

// New returns a customer.
func New(name string) models.Customer { return models.Customer{ID: 1, Name: name} }
