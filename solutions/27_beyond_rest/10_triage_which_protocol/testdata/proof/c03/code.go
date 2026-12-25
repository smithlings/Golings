package c03

import (
	"net/http"
	"sync/atomic"
)

var hours atomic.Pointer[[]byte] // JSON

func Hours(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=240")
	w.Write(*hours.Load())
}
