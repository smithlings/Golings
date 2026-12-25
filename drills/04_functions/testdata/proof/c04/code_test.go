package c04

import (
	"errors"
	"testing"
)

func TestLog(t *testing.T) {
	var got string
	log := func(s string) { got = s }
	Show([]string{"a", "b", "c"}, func(string) error { return nil }, log)
	if got != "3 songs played" {
		t.Errorf("full show: %q", got)
	}
	n, err := Show([]string{"a", "b", "c"}, func(s string) error {
		if s == "b" {
			return errors.New("scratched")
		}
		return nil
	}, log)
	if got != "1 songs played" || n != 1 || err == nil {
		t.Errorf("short show: %q, %d, %v", got, n, err)
	}
}
