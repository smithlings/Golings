package formerrors

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func post(target string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	Routes().ServeHTTP(rec, req)
	return rec
}

func TestSignupValid(t *testing.T) {
	rec := post("/signup", url.Values{"name": {"Ada"}, "email": {"ada@example.com"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Welcome, Ada") {
		t.Errorf("valid signup: %d %q, want 200 and a welcome", rec.Code, rec.Body)
	}
}

func TestSignupInvalid(t *testing.T) {
	tests := []struct {
		name      string
		target    string
		form      url.Values
		wantParts []string
		hint      string
	}{
		{"bad email", "/signup", url.Values{"name": {"Ada <3"}, "email": {"ada-at-example"}},
			[]string{`value="Ada &lt;3"`, `value="ada-at-example"`, "enter an address like ada@example.com"}, ""},
		{"missing name", "/signup", url.Values{"email": {"ada@example.com"}},
			[]string{`value="ada@example.com"`, "name is required"}, ""},
		{"email only in the query string", "/signup?email=ada@example.com", url.Values{"name": {"Ada"}},
			[]string{`value="Ada"`, "email is required"},
			"\nr.FormValue merges the query string into the form, so a link can fill in a field the user left empty."},
	}
	for _, tc := range tests {
		rec := post(tc.target, tc.form)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422 Unprocessable Entity, with the form rendered again from the typed values and the errors from Validate. If you do set 422, check that it is sent before any of the page", tc.name, rec.Code)
		}
		for _, want := range tc.wantParts {
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("%s: response lacks %s:\n%s%s", tc.name, want, rec.Body, tc.hint)
			}
		}
	}
}
