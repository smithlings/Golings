package c09

import (
	"errors"
	"slices"
	"strconv"
	"testing"
)

func TestListsEveryFailure(t *testing.T) {
	var bikes, want []string
	for i := 100; i < 400; i++ {
		bikes = append(bikes, strconv.Itoa(i))
		if i%3 == 0 {
			want = append(want, strconv.Itoa(i))
		}
	}
	got := UnlockAll(bikes, func(bike string) error {
		if n, _ := strconv.Atoi(bike); n%3 == 0 {
			return errors.New("battery is empty")
		}
		return nil
	})
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
