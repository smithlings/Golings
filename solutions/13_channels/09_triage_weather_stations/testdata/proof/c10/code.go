package c10

import "time"

func Collect(answers <-chan Reading, stations int) []Reading {
	var got []Reading
	limit := time.After(10 * time.Second)
	for len(got) < stations {
		select {
		case r := <-answers:
			got = append(got, r)
		case <-limit:
			return got
		}
	}
	return got
}

type Reading struct {
	Station string
	Unix    int64
	Celsius float64
}
