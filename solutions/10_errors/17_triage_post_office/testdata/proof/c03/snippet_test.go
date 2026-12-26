package c03

import "testing"

func TestReady(t *testing.T) {
	if err := Ready("4 Harbour Road", "books", 2500); err != nil {
		t.Errorf("a good parcel gives %v", err)
	}
	if err := Ready("", "", 0); err == nil || err.Error() != "the address is missing\nsay what is in it" {
		t.Errorf("got %v", err)
	}
}
