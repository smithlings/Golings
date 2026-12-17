package corpus

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
)

// Routes registers the order handlers on mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /orders/{id}", s.handleGet)
	mux.HandleFunc("POST /orders/{id}/checkout", s.handleCheckout)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	o, err := s.Find(r.PathValue("id"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (s *Service) handleCheckout(w http.ResponseWriter, r *http.Request) {
	o, err := s.Checkout(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// writeError picks the status code from the cause of err. Anything it does
// not recognise is a 500, and the client sees only a request id.
func (s *Service) writeError(w http.ResponseWriter, err error) {
	if gwErr, ok := errors.AsType[*GatewayError](err); ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(gwErr.RetryAfter.Seconds())))
		http.Error(w, "payment provider busy", http.StatusServiceUnavailable)
		return
	}
	switch {
	case errors.Is(err, ErrNotFound):
		http.Error(w, "no such order", http.StatusNotFound)
	case errors.Is(err, ErrDeclined):
		http.Error(w, "payment declined", http.StatusPaymentRequired)
	default:
		pub := public(err)
		s.Log.Error("request failed", "err", err, "public", pub)
		http.Error(w, pub.Error(), http.StatusInternalServerError)
	}
}

// public returns the error to log next to an internal failure, under a
// request id the client is shown. It formats with %v on purpose: nothing
// may branch on the cause once it has been turned into a 500.
func public(err error) error {
	id := strconv.FormatUint(rand.Uint64(), 36)
	return fmt.Errorf("internal error, request %s: %v", id, err)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v) // the client has gone if this fails
}
