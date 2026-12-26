package c03

import "fmt"

type Date struct{ Year, Month, Day int }

func (d Date) String() string { return fmt.Sprintf("%d-%02d-%02d", d.Year, d.Month, d.Day) }

type Lift struct {
	Name     string
	Serviced *Date
}

func Row(l Lift) string { return l.Name + ": " + cell(l.Serviced) }

func cell(v any) string {
	if v == nil {
		return "never"
	}
	return fmt.Sprint(v)
}
