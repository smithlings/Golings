package c08

import (
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestALostAnswerLeavesOneReport(t *testing.T) {
	archive := map[string]string{}
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		archive[r.URL.Path] = string(body)
		if calls++; calls == 1 {
			panic(http.ErrAbortHandler) // stored, and the answer never arrives
		}
	}))
	defer srv.Close()
	c := &Client{base: srv.URL}
	if err := c.SendReport(t.Context(), "2026-05-03", "312 hires"); err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"/reports/2026-05-03": "312 hires"}; calls != 2 || !maps.Equal(archive, want) {
		t.Errorf("%d calls left %v, want %v", calls, archive, want)
	}
}
