package sessionapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	accounts := map[string]Account{
		"s-1": NewAccount("ada", "tok-ada-77"),
		"s-2": NewAccount("linus", "x9"),
	}
	h := Handler(func(r *http.Request) (Account, bool) {
		a, ok := accounts[r.Header.Get("X-Session")]
		return a, ok
	})

	cases := []struct {
		session   string
		status    int
		name, tok string
	}{
		{"s-1", 200, "ada", "tok-ada-77"},
		{"s-2", 200, "linus", "x9"},
		{"", 401, "", ""},
		{"s-404", 401, "", ""},
	}
	for _, c := range cases {
		req := httptest.NewRequest("GET", "/api/me", nil)
		if c.session != "" {
			req.Header.Set("X-Session", c.session)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.status {
			t.Errorf("session %q: status %d, want %d", c.session, rec.Code, c.status)
			continue
		}
		if c.status != 200 {
			continue
		}
		var got map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Errorf("session %q: body %q is not JSON: %v", c.session, rec.Body.String(), err)
			continue
		}
		if got["name"] != c.name || got["csrf_token"] != c.tok {
			t.Errorf("session %q: body %s, want name %q and csrf_token %q",
				c.session, rec.Body.String(), c.name, c.tok)
		}
	}
}
