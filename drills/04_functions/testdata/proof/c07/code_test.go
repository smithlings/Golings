package c07

import (
	"errors"
	"slices"
	"testing"
)

func run(taken string) (events []string, err error) {
	book := func(room string) (func(), error) {
		if room == taken {
			return nil, errors.New("taken")
		}
		events = append(events, "+"+room)
		return func() { events = append(events, "-"+room) }, nil
	}
	err = Broadcast([]string{"a", "b", "c"}, book, func() { events = append(events, "show") })
	return events, err
}

func TestAllRoomsUntilTheEnd(t *testing.T) {
	got, err := run("")
	if want := []string{"+a", "+b", "+c", "show", "-c", "-b", "-a"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestOneRoomIsTaken(t *testing.T) {
	got, err := run("c")
	if want := []string{"+a", "+b", "-b", "-a"}; err == nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v, want %v and an error", got, err, want)
	}
}
