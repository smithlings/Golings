package corpus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// ErrDeclined is returned when the card issuer refuses a charge. Retrying
// does not help.
var ErrDeclined = errors.New("payment declined")

// GatewayError is returned when the gateway is down or busy. RetryAfter is
// how long it asked us to wait, or zero.
type GatewayError struct {
	Status     int
	RetryAfter time.Duration
}

func (e *GatewayError) Error() string {
	return fmt.Sprintf("gateway returned %d (retry after %s)", e.Status, e.RetryAfter)
}

// Gateway talks to the payment provider's HTTP API.
type Gateway struct {
	BaseURL string
	Key     string
	Client  *http.Client
}

type chargeRequest struct {
	Reference string `json:"reference"`
	Cents     int64  `json:"amount"`
	Currency  string `json:"currency"`
}

type chargeReply struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

// Charge asks the gateway to take payment for an order and returns the
// gateway's payment id.
func (g *Gateway) Charge(ctx context.Context, o Order) (string, error) {
	body, err := json.Marshal(chargeRequest{Reference: o.ID, Cents: o.Cents, Currency: o.Currency})
	if err != nil {
		return "", fmt.Errorf("encode charge %s: %w", o.ID, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.BaseURL+"/v2/charges", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build charge %s: %w", o.ID, err)
	}
	req.Header.Set("Authorization", "Bearer "+g.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("charge %s: %w", o.ID, err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusPaymentRequired:
		var reply chargeReply
		_ = json.NewDecoder(resp.Body).Decode(&reply) // the reason is optional
		return "", fmt.Errorf("charge %s (%s): %w", o.ID, reply.Reason, ErrDeclined)
	case resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusTooManyRequests:
		gwErr := &GatewayError{Status: resp.StatusCode, RetryAfter: retryAfter(resp.Header)}
		return "", fmt.Errorf("charge %s: %v", o.ID, gwErr)
	case resp.StatusCode != http.StatusCreated:
		err := resp.Status
		return "", fmt.Errorf("charge %s: unexpected reply %v", o.ID, err)
	}

	var reply chargeReply
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return "", fmt.Errorf("decode reply for %s: %s", o.ID, err)
	}
	return reply.ID, nil
}

// retryAfter reads a Retry-After header given in seconds.
func retryAfter(h http.Header) time.Duration {
	n, err := strconv.Atoi(h.Get("Retry-After"))
	if err != nil || n < 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}
