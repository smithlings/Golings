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

// problem is one thing wrong with a user, and the field it is about.
type problem struct {
	field, msg string
}

// check lists every problem with u, in the order Name, Email, Password, Age.
func check(u User) []problem {
	var ps []problem
	if strings.TrimSpace(u.Name) == "" {
		ps = append(ps, problem{"name", "name is required"})
	}
	if !strings.Contains(u.Email, "@") {
		ps = append(ps, problem{"email", "email must contain @"})
	}
	if len(u.Password) < 8 {
		ps = append(ps, problem{"password", "password must be at least 8 bytes"})
	}
	if u.Age < 13 {
		ps = append(ps, problem{"age", "age must be 13 or more"})
	}
	return ps
}

// Validate returns nil for a user who may sign up. Otherwise it returns
// the first problem, checking Name, Email, Password and Age in that order.
func Validate(u User) error {
	if ps := check(u); len(ps) > 0 {
		return errors.New(ps[0].msg)
	}
	return nil
}

// Problems maps each field with a problem to what is wrong with it. A user
// who may sign up gets an empty map.
func Problems(u User) map[string]string {
	m := map[string]string{}
	for _, p := range check(u) {
		m[p.field] = p.msg
	}
	return m
}
