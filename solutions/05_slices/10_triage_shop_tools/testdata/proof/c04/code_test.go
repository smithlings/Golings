package c04

import "testing"

func TestEachCustomerKeepsTheirGift(t *testing.T) {
	basket := make([]string, 0, 10)
	basket = append(basket, "tea", "cup")
	a, b := WithGift(basket, "mug"), WithGift(basket, "pen")
	if a[2] != "mug" || b[2] != "pen" {
		t.Errorf("got %v and %v", a, b)
	}
}
