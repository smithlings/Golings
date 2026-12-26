package c07

import (
	"net/http/httptest"
	"strings"
	"testing"
)

type Form struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type FieldError struct{ Field string }

func (e *FieldError) Error() string { return e.Field + " is missing" }

func TestACompleteFormIsRefused(t *testing.T) {
	body := `{"name": "Ada", "phone": "555-0100"}`
	w := httptest.NewRecorder()
	Register(w, httptest.NewRequest("POST", "/patients", strings.NewReader(body)))
	if w.Code != 422 {
		t.Errorf("got %d, want 422 for a complete form", w.Code)
	}
}
