package main

import "fmt"

func bill(r repair) string {
	return fmt.Sprintf("%s: %d.%02d", r.owner.name, r.cents/100, r.cents%100)
}
