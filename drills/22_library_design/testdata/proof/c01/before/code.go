package before

import "time"

func Next(p string, t time.Time) (time.Time, error) {
	return search(p, t)
}

func search(p string, t time.Time) (time.Time, error) { return t.Add(6 * time.Hour), nil }
