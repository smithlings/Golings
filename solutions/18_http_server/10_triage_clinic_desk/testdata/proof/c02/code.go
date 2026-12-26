package c02

import (
	"fmt"
	"net/http"
)

var fees = map[string]int{"check-up": 4500, "vaccination": 2550, "x-ray": 8000}

func Fee(w http.ResponseWriter, r *http.Request) {
	cents, ok := fees[r.PathValue("treatment")]
	if !ok {
		http.Error(w, "no such treatment", http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, "%d.%02d\n", cents/100, cents%100)
}
