package c06

import (
	"net/http"
	"strings"
)

func StaffOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("X-Real-IP"), "10.") {
			http.Error(w, "only from inside the clinic", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
