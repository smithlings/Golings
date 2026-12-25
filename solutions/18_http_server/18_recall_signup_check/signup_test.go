package signup

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	all := []error{ErrNoName, ErrBadEmail, ErrTooYoung}
	tests := []struct {
		name string
		form Form
		want []error
	}{
		{"good", Form{"Ada", "ada@example.com", 30}, nil},
		{"no name", Form{" ", "ada@example.com", 30}, []error{ErrNoName}},
		{"bad email only", Form{"Ada", "ada.example.com", 30}, []error{ErrBadEmail}},
		{"too young only", Form{"Ada", "ada@example.com", 12}, []error{ErrTooYoung}},
		{"two problems", Form{"", "nope", 20}, []error{ErrNoName, ErrBadEmail}},
		{"three problems", Form{"", "nope", 5}, all},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.form)
			if len(tt.want) == 0 {
				if err != nil {
					t.Fatalf("Validate(%+v) = %v, want nil", tt.form, err)
				}
				return
			}
			for _, e := range all {
				wanted := false
				for _, w := range tt.want {
					wanted = wanted || w == e
				}
				if got := errors.Is(err, e); got != wanted {
					t.Errorf("Validate(%+v): errors.Is(err, %q) = %v, want %v (err = %v)", tt.form, e, got, wanted, err)
				}
			}
		})
	}
}

func post(vals url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(vals.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	Handler(rec, req)
	return rec
}

func TestHandlerGood(t *testing.T) {
	rec := post(url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "age": {"30"}})
	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
}

func TestHandlerListsEveryProblem(t *testing.T) {
	rec := post(url.Values{"name": {""}, "email": {"nope"}, "age": {"5"}})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	body := rec.Body.String()
	for _, e := range []error{ErrNoName, ErrBadEmail, ErrTooYoung} {
		if !strings.Contains(body, e.Error()) {
			t.Errorf("body %q does not mention %q", body, e)
		}
	}
	if lines := strings.Split(strings.TrimSpace(body), "\n"); len(lines) != 3 {
		t.Errorf("body has %d lines, want 3: %q", len(lines), body)
	}
}

func TestHandlerOnlyTheProblemsThatApply(t *testing.T) {
	rec := post(url.Values{"name": {"Ada"}, "email": {"nope"}, "age": {"30"}})
	body := rec.Body.String()
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(body, ErrBadEmail.Error()) {
		t.Fatalf("got %d %q, want 422 mentioning the email", rec.Code, body)
	}
	for _, e := range []error{ErrNoName, ErrTooYoung} {
		if strings.Contains(body, e.Error()) {
			t.Errorf("body %q mentions %q, which does not apply", body, e)
		}
	}
}
