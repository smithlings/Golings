package signup

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"maps"
	"testing"
)

func TestProblems(t *testing.T) {
	tests := []struct {
		name string
		u    User
		want map[string]string
	}{
		{"valid", User{"Ada", "ada@example.com", "correct horse", 30}, map[string]string{}},
		{"one problem", User{"Ada", "ada.example.com", "correct horse", 30}, map[string]string{
			"email": "email must contain @",
		}},
		{"three problems", User{"  ", "ada@example.com", "short", 9}, map[string]string{
			"name":     "name is required",
			"password": "password must be at least 8 bytes",
			"age":      "age must be 13 or more",
		}},
		{"all four", User{}, map[string]string{
			"name":     "name is required",
			"email":    "email must contain @",
			"password": "password must be at least 8 bytes",
			"age":      "age must be 13 or more",
		}},
		{"age 13 is fine", User{"Ada", "ada@example.com", "correct horse", 13}, map[string]string{}},
	}
	for _, tt := range tests {
		got := Problems(tt.u)
		if !maps.Equal(got, tt.want) {
			t.Errorf("%s: Problems(%+v) = %v, want %v", tt.name, tt.u, got, tt.want)
		}
	}
}

func TestValidateStillReportsFirst(t *testing.T) {
	u := User{Name: "", Email: "nope", Password: "x", Age: 9}
	err := Validate(u)
	if err == nil || err.Error() != "name is required" {
		t.Errorf("Validate(%+v) = %v, want the name problem", u, err)
	}
	if err := Validate(User{"Ada", "ada@example.com", "correct horse", 13}); err != nil {
		t.Errorf("Validate of a valid user = %v, want nil", err)
	}
}
