package c01

import "testing"

func TestBothCustomersGetThePen(t *testing.T) {
	basket := make([]string, 0, 10)
	basket = append(basket, "tea", "cup")
	a, b := WithGift(basket, "mug"), WithGift(basket, "pen")
	if a[2] != "pen" || b[2] != "pen" {
		t.Errorf("got %v and %v, want the second gift in both", a, b)
	}
}
