package customers

import "example.org/garage/models"

// New returns a customer.
func New(name string) models.Customer { return models.Customer{ID: 1, Name: name} }

// LastWork returns what was done for a customer the last time.
func LastWork(done []models.Order) string { return done[len(done)-1].Work }
