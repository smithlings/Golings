package c06

import (
	"os"
	"time"
)

var broken = os.Getenv("BUG") != ""

type Loaf struct {
	Name  string
	cents int
	baked time.Time
}

func Bake(name string, cents int) Loaf {
	return Loaf{Name: name, cents: cents, baked: time.Now()}
}

func (l Loaf) Price() int {
	limit := 4 * time.Hour
	if broken {
		limit = 4 * time.Minute
	}
	if time.Since(l.baked) >= limit {
		return l.cents / 2
	}
	return l.cents
}
