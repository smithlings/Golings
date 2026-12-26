package main

type repair struct {
	owner customer
	cents int
}

func (r repair) paid(cents int) bool {
	return cents >= r.cents
}
