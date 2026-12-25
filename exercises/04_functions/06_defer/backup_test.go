package backup

import (
	"errors"
	"slices"
	"testing"
)

var errDiskFull = errors.New("disk full")

func TestBackupSucceeds(t *testing.T) {
	var steps []string
	if err := Backup(&steps, func() error { return nil }); err != nil {
		t.Fatalf("Backup returned %v", err)
	}
	want := []string{"lock", "open", "copy", "close", "unlock", "ok"}
	if !slices.Equal(steps, want) {
		t.Errorf("steps = %q, want %q", steps, want)
	}
}

func TestBackupFails(t *testing.T) {
	var steps []string
	if err := Backup(&steps, func() error { return errDiskFull }); !errors.Is(err, errDiskFull) {
		t.Errorf("Backup returned %v, want the error of copyFiles: %v", err, errDiskFull)
	}
	want := []string{"lock", "open", "close", "unlock", "failed"}
	if !slices.Equal(steps, want) {
		t.Errorf("steps = %q, want %q: cleanup must run on the error path too", steps, want)
	}
}

func TestBackupPanics(t *testing.T) {
	var steps []string
	var caught any
	func() {
		defer func() { caught = recover() }()
		Backup(&steps, func() error { panic("index out of range") })
	}()
	if caught != "index out of range" {
		t.Errorf("the caller of Backup caught %v, want the panic of copyFiles: a bug in it must not look like a normal return", caught)
	}
	want := []string{"lock", "open", "close", "unlock", "failed"}
	if !slices.Equal(steps, want) {
		t.Errorf("steps = %q after a panic in copyFiles, want %q: no line after the panic runs, only what was deferred", steps, want)
	}
}
