package c06

import (
	"errors"
	"fmt"
)

type TooLong struct{ Cm int }

func (e TooLong) Error() string {
	return fmt.Sprintf("%d cm too long", e.Cm)
}

func Accept(cm int) error {
	if cm > 120 {
		return &TooLong{Cm: cm - 120}
	}
	return nil
}

func Over(err error) int {
	var long TooLong
	if errors.As(err, &long) {
		return long.Cm
	}
	return 0
}
