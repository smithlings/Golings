package c10

import (
	"errors"
	"fmt"
	"testing"
)

type calendar struct {
	slot string
	err  error
}

func (c calendar) FirstFree(string) (string, error) { return c.slot, c.err }

func TestTheKindOfErrorDecides(t *testing.T) {
	wrapped := fmt.Errorf("Dr Berg: %w", ErrNoSlot)
	down := errors.New("calendar is down")
	for _, c := range []struct {
		in   calendar
		want string
		err  error
	}{
		{calendar{slot: "14:30"}, "14:30", nil},
		{calendar{err: ErrNoSlot}, "waiting list", nil},
		{calendar{err: wrapped}, "", wrapped},
		{calendar{err: down}, "", down},
	} {
		if got, err := Offer(c.in, "Dr Berg"); got != c.want || err != c.err {
			t.Errorf("%+v: %q, %v", c.in, got, err)
		}
	}
}
