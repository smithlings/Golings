package after

import "time"

func Next(port string, after time.Time) (high time.Time, err error) {
	return search(port, after)
}

func search(p string, t time.Time) (time.Time, error) { return t.Add(6 * time.Hour), nil }
