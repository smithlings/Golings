package signup

import (
	"errors"
	"strings"
)

// User is what the signup form sends.
type User struct {
	Name     string
	Email    string
	Password string
	Age      int
}

// Validate returns nil for a user who may sign up. Otherwise it returns
// the first problem, checking Name, Email, Password and Age in that order.
func Validate(u User) error {
	if strings.TrimSpace(u.Name) == "" {
		return errors.New("name is required")
	}
	if !strings.Contains(u.Email, "@") {
		return errors.New("email must contain @")
	}
	if len(u.Password) < 8 {
		return errors.New("password must be at least 8 bytes")
	}
	if u.Age < 13 {
		return errors.New("age must be 13 or more")
	}
	return nil
}
