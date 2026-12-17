package sessioncookie

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newApp() http.Handler {
	return NewApp(map[string]string{"ada": "lovelace", "linus": "torvalds"}).Routes()
}

func do(h http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == "session" {
			return c
		}
	}
	t.Fatalf("no session cookie in the response")
	return nil
}

func TestForgedCookie(t *testing.T) {
	app := newApp()
	for _, value := range []string{"ada", "linus"} {
		rec := do(app, "GET", "/me", "", &http.Cookie{Name: "session", Value: value})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("GET /me with a hand-made cookie session=%s: %d %q, want 401. The cookie must not say who the user is: put a random ID in it (crypto/rand.Text) and keep a map from IDs to users on the server",
				value, rec.Code, rec.Body)
		}
	}
}

func TestLoginLogout(t *testing.T) {
	app := newApp()
	if rec := do(app, "POST", "/login", "user=ada&password=babbage"); rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong password: status %d, want 401", rec.Code)
	}

	rec := do(app, "POST", "/login", "user=ada&password=lovelace")
	c := sessionCookie(t, rec)
	if len(c.Value) < 20 || strings.Contains(c.Value, "ada") {
		t.Errorf("session cookie value %q, want a long random ID that does not contain the user name", c.Value)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("session cookie %s, want HttpOnly, Secure, SameSite=Lax and Path=/", c)
	}

	if rec := do(app, "GET", "/me", "", c); rec.Code != http.StatusOK || rec.Body.String() != "Signed in as ada" {
		t.Errorf("GET /me with the session: %d %q, want 200 Signed in as ada", rec.Code, rec.Body)
	}

	other := sessionCookie(t, do(app, "POST", "/login", "user=linus&password=torvalds"))
	if other.Value == c.Value {
		t.Errorf("two logins got the same session ID %q", c.Value)
	}

	rec = do(app, "POST", "/logout", "", c)
	if gone := sessionCookie(t, rec); gone.MaxAge >= 0 {
		t.Errorf("logout sent %s, want MaxAge < 0 so the browser deletes it", gone)
	}
	if rec := do(app, "GET", "/me", "", c); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /me with the old cookie after logout: %d, want 401. Forget the session on the server too", rec.Code)
	}
	if rec := do(app, "GET", "/me", "", other); rec.Body.String() != "Signed in as linus" {
		t.Errorf("logout of ada also affected linus: %q", rec.Body)
	}
}
