package buslists

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// people returns n passengers with the names P1, P2 and so on.
func people(n int) []Passenger {
	list := make([]Passenger, n)
	for i := range list {
		list[i] = Passenger{Name: fmt.Sprintf("P%d", i+1), Stop: "Station"}
	}
	return list
}

func names(list []Passenger) string {
	var all []string
	for _, p := range list {
		all = append(all, p.Name)
	}
	return strings.Join(all, " ")
}

// lists checks the names on each bus.
func lists(t *testing.T, when string, buses []Bus, want ...string) {
	t.Helper()
	if len(buses) != len(want) {
		t.Fatalf("%s: there are %d buses, want %d", when, len(buses), len(want))
	}
	for i, bus := range buses {
		if got := names(bus.List); got != want[i] {
			t.Errorf("%s: bus %d has the list\n\t%s\nwant\n\t%s", when, i+1, got, want[i])
		}
	}
}

func join(t *testing.T, buses []Bus, number int, name string) {
	t.Helper()
	if err := Join(buses, number, Passenger{Name: name, Stop: "Harbour"}); err != nil {
		t.Errorf("Join of %s on bus %d: %v", name, number, err)
	}
}

func TestSplit(t *testing.T) {
	buses := Split(people(8), 5, 2)
	lists(t, "after Split", buses, "P1 P2 P3", "P4 P5 P6", "P7 P8")
	for i, bus := range buses {
		if bus.Number != i+1 || bus.Places != 5 {
			t.Errorf("bus %d has the number %d and %d places, want 5 places", i+1, bus.Number, bus.Places)
		}
	}
	lists(t, "two full buses", Split(people(4), 2, 0), "P1 P2", "P3 P4")
	if buses := Split(nil, 5, 2); len(buses) != 0 {
		t.Errorf("without bookings there are %d buses, want none", len(buses))
	}
}

func TestLindJoinsBus1(t *testing.T) {
	bookings := []Passenger{{"Haddad", "Old Town"}, {"Kim", "Station"}, {"Novak", "Old Town"}, {"Osei", "Station"}, {"Petrov", "Station"}}
	buses := Split(bookings, 4, 2)
	join(t, buses, 1, "Lind")
	lists(t, "Lind joined bus 1", buses, "Haddad Kim Lind", "Novak Osei", "Petrov")

	want := "Bus 2, 2 people, 2 seats free\n  1  Novak      Old Town\n  2  Osei       Station\n"
	if got := Print(buses[1]); got != want {
		t.Errorf("the driver of bus 2 gets\n%s\nwant\n%s", got, want)
	}
	if got := names(bookings); got != "Haddad Kim Novak Osei Petrov" {
		t.Errorf("the hotel gets the bookings\n\t%s\nwant\n\tHaddad Kim Novak Osei Petrov", got)
	}
}

func TestJoinUntilFull(t *testing.T) {
	buses := Split(people(8), 5, 2)
	for i := range 2 {
		for number := range 3 {
			join(t, buses, number+1, fmt.Sprintf("Late%d%d", number+1, i+1))
		}
	}
	lists(t, "two more on each bus", buses, "P1 P2 P3 Late11 Late12", "P4 P5 P6 Late21 Late22", "P7 P8 Late31 Late32")
}

func TestLeave(t *testing.T) {
	bookings := people(8)
	buses := Split(bookings, 5, 2)
	Leave(buses, "P2")
	Leave(buses, "P4")
	Leave(buses, "Nobody")
	lists(t, "P2 and P4 left", buses, "P1 P3", "P5 P6", "P7 P8")
	if got := names(bookings); got != "P1 P2 P3 P4 P5 P6 P7 P8" {
		t.Errorf("P2 and P4 left their buses, and now the bookings are\n\t%s\nwant\n\tP1 P2 P3 P4 P5 P6 P7 P8", got)
	}
	join(t, buses, 1, "P4")
	join(t, buses, 1, "New")
	lists(t, "P4 and New joined bus 1", buses, "P1 P3 P4 New", "P5 P6", "P7 P8")
}

func TestOfficeChangesTheBookings(t *testing.T) {
	bookings := people(4)
	buses := Split(bookings, 3, 1)
	bookings[0].Name = "Changed"
	slices.Reverse(bookings)
	lists(t, "the office changed its bookings", buses, "P1 P2", "P3 P4")
}

func TestJoinRefuses(t *testing.T) {
	buses := Split(people(5), 3, 1)
	join(t, buses, 1, "Late")
	for _, c := range []struct {
		number    int
		name, why string
	}{
		{0, "New", "there is no bus 0"},
		{4, "New", "there is no bus 4"},
		{1, "New", "bus 1 is full"},
		{2, "Late", "Late is on bus 1"},
		{2, "P5", "P5 is on bus 3"},
	} {
		if err := Join(buses, c.number, Passenger{Name: c.name}); err == nil {
			t.Errorf("%s joins bus %d without an error, but %s", c.name, c.number, c.why)
		}
	}
	lists(t, "after the refused ones", buses, "P1 P2 Late", "P3 P4", "P5")
}
