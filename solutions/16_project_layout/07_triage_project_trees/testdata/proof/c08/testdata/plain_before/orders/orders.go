package orders

import "example.org/garage/models"

// New returns an order for c.
func New(c models.Customer, work string) models.Order { return models.Order{Customer: c, Work: work} }

// Title names an order in the list.
func Title(o models.Order) string { return o.Customer.Name + ": " + o.Work }
