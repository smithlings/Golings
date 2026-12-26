package c06

import (
	"fmt"
	"strings"
)

func Programme(films []Film) string {
	var b strings.Builder
	for i := 0; i < len(films); i++ {
		film := films[i]
		_, _ = fmt.Fprintf(&b, "%s  %s\n", film.Start, film.Title)
	}
	return b.String()
}

type Film struct{ Title, Start string }
