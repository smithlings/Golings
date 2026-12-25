package c07

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type Shop struct {
	save        func(r *http.Request) (string, error)
	sendInvoice func(ctx context.Context, order string) error
}

func (s *Shop) Order(w http.ResponseWriter, r *http.Request) {
	order, err := s.save(r)
	if err != nil {
		http.Error(w, "the order was not saved", http.StatusInternalServerError)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := s.sendInvoice(ctx, order); err != nil {
			slog.Error("invoice not sent", "order", order, "error", err)
		}
	}()
	w.WriteHeader(http.StatusCreated)
}
