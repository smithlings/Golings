package c10

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

func finished(ctx context.Context, c *http.Client, url string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("status %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	return string(body) == "finished", err
}

func Wait(ctx context.Context, c *http.Client, url string) error {
	for {
		done, err := finished(ctx, c, url)
		if done {
			return nil
		}
		if err != nil {
			slog.Warn("report: asking again in 30 seconds", "error", err)
		}
		select {
		case <-time.After(30 * time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
