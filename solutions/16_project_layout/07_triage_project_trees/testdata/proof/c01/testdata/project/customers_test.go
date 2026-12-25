package main

import "testing"

func TestCustomer(t *testing.T) {
	if (customer{"Ada"}).name != "Ada" {
		t.Error("no name")
	}
}
