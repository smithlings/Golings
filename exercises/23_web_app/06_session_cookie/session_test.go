package sessioncookie

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestApp() http.Handler {
	return NewApp(map[string]string{"grace": "hopper", "linus": "torvalds"}).Routes()
}

func doRequest(h http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func cookieFromLogin(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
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
	app := newTestApp()
	for _, value := range []string{"grace", "linus"} {
		rec := doRequest(app, "GET", "/me", "", &http.Cookie{Name: "session", Value: value})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("GET /me with a hand-made cookie session=%s: %d %q, want 401. A cookie that names the user lets anyone be anyone",
				value, rec.Code, rec.Body)
		}
	}
}

func TestLoginLogout(t *testing.T) {
	app := newTestApp()
	if rec := doRequest(app, "POST", "/login", "user=grace&password=babbage"); rec.Code != http.StatusUnauthorized {
		t.Errorf("wrong password: status %d, want 401", rec.Code)
	}

	rec := doRequest(app, "POST", "/login", "user=grace&password=hopper")
	c := cookieFromLogin(t, rec)
	if len(c.Value) < 20 || strings.Contains(c.Value, "grace") {
		t.Errorf("session cookie value %q, want a long random ID that does not contain the user name", c.Value)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("session cookie %s, want HttpOnly, Secure, SameSite=Lax and Path=/", c)
	}

	if rec := doRequest(app, "GET", "/me", "", c); rec.Code != http.StatusOK || rec.Body.String() != "Signed in as grace" {
		t.Errorf("GET /me with the session: %d %q, want 200 Signed in as grace", rec.Code, rec.Body)
	}

	other := cookieFromLogin(t, doRequest(app, "POST", "/login", "user=linus&password=torvalds"))
	if other.Value == c.Value {
		t.Errorf("two logins got the same session ID %q", c.Value)
	}

	rec = doRequest(app, "POST", "/logout", "", c)
	if gone := cookieFromLogin(t, rec); gone.MaxAge >= 0 {
		t.Errorf("logout sent %s, want MaxAge < 0 so the browser deletes it", gone)
	}
	if rec := doRequest(app, "GET", "/me", "", c); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /me with the old cookie after logout: %d, want 401. The server still accepts the session", rec.Code)
	}
	if rec := doRequest(app, "GET", "/me", "", other); rec.Body.String() != "Signed in as linus" {
		t.Errorf("logout of grace also affected linus: %q", rec.Body)
	}
}

// A counter padded to 20 digits is long too, but whoever holds one ID can
// work out the next. Random IDs of that length differ almost everywhere.
func TestSessionIDsAreNotGuessable(t *testing.T) {
	app := newTestApp()
	a := cookieFromLogin(t, doRequest(app, "POST", "/login", "user=grace&password=hopper")).Value
	b := cookieFromLogin(t, doRequest(app, "POST", "/login", "user=linus&password=torvalds")).Value
	differ := max(len(a), len(b)) - min(len(a), len(b))
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			differ++
		}
	}
	if differ < 8 {
		t.Errorf("two logins got the session IDs %q and %q, which differ in %d characters: grace can guess the ID of linus. Want random IDs", a, b, differ)
	}
}

// A scrambled counter looks random, but it is the same again in every App, so
// anyone who knows how it is made can work out every ID.
func TestSessionIDsAreNotRepeatable(t *testing.T) {
	const login = "user=grace&password=hopper"
	a := cookieFromLogin(t, doRequest(newTestApp(), "POST", "/login", login)).Value
	b := cookieFromLogin(t, doRequest(newTestApp(), "POST", "/login", login)).Value
	if a == b {
		t.Errorf("the first login of two new Apps got the same session ID %q: it is computed, not random. After a restart, old cookies would fit new sessions", a)
	}
}
