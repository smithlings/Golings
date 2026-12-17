package embed

import "testing"

func TestWelcome(t *testing.T) {
	t.Chdir(t.TempDir()) // run from somewhere else, as an installed binary would
	got, err := Welcome(Student{Name: "Ada", First: "01_hello"})
	if err != nil {
		t.Fatalf("Welcome from another directory: %v, want no error", err)
	}
	want := "Welcome to golings, Ada!\nYour first exercise is 01_hello.\n"
	if got != want {
		t.Errorf("Welcome = %q, want %q", got, want)
	}
}
