package c01

import "fmt"

func News() []func() string {
	var out []func() string
	for hour := 6; hour < 10; hour++ {
		out = append(out, func() string {
			return fmt.Sprintf("Good morning, it is %d o'clock.", hour)
		})
	}
	return out
}
