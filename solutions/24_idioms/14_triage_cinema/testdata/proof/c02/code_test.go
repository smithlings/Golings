package c02

import "testing"

func TestEverySecondNeighbourStays(t *testing.T) {
	bookings := []Booking{{Name: "Ana"}}
	for range 12 {
		bookings = append(bookings, Booking{Name: "school", Cancelled: true})
	}
	bookings = append(bookings, Booking{Name: "Tom"})
	if got := DropCancelled(bookings); len(got) != 2+6 {
		t.Errorf("%d bookings, want Ana, Tom and six cancelled ones", len(got))
	}
}

func TestASingleOneIsRemoved(t *testing.T) {
	got := DropCancelled([]Booking{{Name: "Ana"}, {Name: "Ida", Cancelled: true}, {Name: "Tom"}})
	if len(got) != 2 || got[0].Name != "Ana" || got[1].Name != "Tom" {
		t.Errorf("got %v", got)
	}
}
