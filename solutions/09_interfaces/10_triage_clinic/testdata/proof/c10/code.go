package c10

import "errors"

var ErrNoSlot = errors.New("no free slot")

type Calendar interface {
	FirstFree(doctor string) (string, error)
}

func Offer(calendar Calendar, doctor string) (string, error) {
	slot, err := calendar.FirstFree(doctor)
	if err == ErrNoSlot {
		return "waiting list", nil
	}
	return slot, err
}
