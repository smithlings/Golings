package backup

import (
	"errors"
	"slices"
	"testing"
)

func TestBackupSucceeds(t *testing.T) {
	var steps []string
	if err := Backup(&steps, false); err != nil {
		t.Fatalf("Backup returned %v", err)
	}
	want := []string{"lock", "open", "copy", "close", "unlock"}
	if !slices.Equal(steps, want) {
		t.Errorf("steps = %q, want %q", steps, want)
	}
}

func TestBackupFails(t *testing.T) {
	var steps []string
	if err := Backup(&steps, true); !errors.Is(err, ErrCopy) {
		t.Fatalf("Backup error = %v, want ErrCopy", err)
	}
	want := []string{"lock", "open", "close", "unlock"}
	if !slices.Equal(steps, want) {
		t.Errorf("steps = %q, want %q: cleanup must run on the error path too", steps, want)
	}
}
