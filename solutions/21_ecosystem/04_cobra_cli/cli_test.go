package cli

import (
	"bytes"
	"testing"
)

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := NewRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestGreet(t *testing.T) {
	out, err := run(t, "greet", "ada")
	if err != nil || out != "Hello, ada!\n" {
		t.Errorf("golings greet ada = %q, %v; want %q, nil", out, err, "Hello, ada!\n")
	}
}

func TestGreetShout(t *testing.T) {
	out, err := run(t, "greet", "--shout", "ada")
	if err != nil || out != "HELLO, ADA!\n" {
		t.Errorf("golings greet --shout ada = %q, %v; want %q, nil", out, err, "HELLO, ADA!\n")
	}
}

func TestGreetNeedsName(t *testing.T) {
	if _, err := run(t, "greet"); err == nil {
		t.Errorf("golings greet with no name returned no error. Use cobra.ExactArgs(1)")
	}
}
