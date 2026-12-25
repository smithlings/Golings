package c05

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTheLogAlwaysSays200(t *testing.T) {
	var log strings.Builder
	h := LogStatus(slog.New(slog.NewTextHandler(&log, nil)), http.NotFoundHandler())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/visits/9", nil))
	if w.Code != 404 || !strings.Contains(log.String(), "status=200") {
		t.Errorf("answered %d and logged %q, want a 404 logged as 200", w.Code, log.String())
	}
}
