package users

import (
	"errors"
	"testing"
)

func TestName(t *testing.T) {
	d := &Directory{names: map[int]string{1: "Ada"}}
	_, err := d.Name(7)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Name(7) error %v does not wrap ErrNotFound: use %%w", err)
	}
	if err.Error() != "user 7: not found" {
		t.Errorf("Name(7) error = %q, want %q", err, "user 7: not found")
	}
}

func TestGreeting(t *testing.T) {
	d := &Directory{names: map[int]string{1: "Ada"}}
	if got, err := Greeting(d, 1); err != nil || got != "Hello, Ada" {
		t.Errorf("Greeting(1) = %q, %v; want %q, nil", got, err, "Hello, Ada")
	}
	if got, err := Greeting(d, 7); err != nil || got != "Hello, guest" {
		t.Errorf("Greeting(7) = %q, %v; want %q, nil", got, err, "Hello, guest")
	}
}
