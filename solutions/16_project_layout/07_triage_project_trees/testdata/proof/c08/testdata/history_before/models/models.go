package models

type Customer struct {
	ID   int
	Name string
}

type Order struct {
	Customer Customer
	Work     string
}
