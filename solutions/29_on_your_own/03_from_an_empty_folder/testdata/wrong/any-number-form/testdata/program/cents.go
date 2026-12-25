// Wrong: takes +3, .5 and 5. for amounts.

package main

import (
	"fmt"
	"regexp"
	"strconv"
)

// Cents is an amount of money. A float could not hold 0.10 exactly.
type Cents int

const highest = 10000_00

var amountForm = regexp.MustCompile(`^\+?(\d{0,5})(?:\.(\d{0,2}))?$`)

// ParseCents reads an amount such as 90, 12.5 or 12.50.
func ParseCents(s string) (Cents, error) {
	m := amountForm.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("%q is not an amount such as 12.50, from 0.01 to 10000", s)
	}
	// 12.5 has 50 cents, not 5. The form allows digits only, so Atoi cannot fail.
	whole, _ := strconv.Atoi(m[1])
	part, _ := strconv.Atoi((m[2] + "00")[:2])
	c := Cents(whole*100 + part)
	if c == 0 || c > highest {
		return 0, fmt.Errorf("%s is not between 0.01 and 10000", s)
	}
	return c, nil
}

// String works for amounts that are not negative, and there are no others here.
func (c Cents) String() string { return fmt.Sprintf("%d.%02d", int(c)/100, int(c)%100) }
