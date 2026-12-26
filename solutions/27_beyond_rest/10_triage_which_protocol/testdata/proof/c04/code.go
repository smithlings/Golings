package c04

import (
	"context"
	"encoding/json"
	"net/http"
)

type Payment struct{ Order string }

type Shop struct {
	print func(ctx context.Context, order string) error
}

func (s *Shop) Paid(w http.ResponseWriter, r *http.Request) {
	var p Payment
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "not a payment", http.StatusBadRequest)
		return
	}
	if err := s.print(context.WithoutCancel(r.Context()), p.Order); err != nil {
		http.Error(w, "the printer is broken", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
