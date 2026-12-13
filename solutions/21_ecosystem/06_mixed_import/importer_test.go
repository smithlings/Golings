package importer

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestImport(t *testing.T) {
	var running, peak atomic.Int32
	var mu sync.Mutex
	saved := map[uuid.UUID]string{}
	save := func(ctx context.Context, s Student) error {
		n := running.Add(1)
		defer running.Add(-1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		time.Sleep(10 * time.Millisecond)
		mu.Lock()
		saved[s.ID] = s.Name
		mu.Unlock()
		return nil
	}

	names := []string{" Ada ", "Grace", "Linus", "Ken", "Rob", "Robert", "Russ", "Ian"}
	got, err := Import(t.Context(), names, save)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	want := make([]Student, len(names))
	for i, name := range names {
		want[i] = Student{Name: strings.TrimSpace(name)}
	}
	if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(Student{}, "ID")); diff != "" {
		t.Errorf("Import students mismatch (-want +got):\n%s", diff)
	}
	seen := map[uuid.UUID]bool{}
	for _, s := range got {
		if version := s.ID[6] >> 4; version != 7 || seen[s.ID] {
			t.Errorf("student %q has ID %v; want a fresh version 7 UUID", s.Name, s.ID)
		}
		seen[s.ID] = true
	}
	if len(saved) != len(names) {
		t.Errorf("saved %d students, want %d", len(saved), len(names))
	}
	if p := peak.Load(); p < 2 || p > 4 {
		t.Errorf("%d saves ran at once; want them concurrent, at most 4", p)
	}
}

func TestImportRejectsBlankName(t *testing.T) {
	var saves atomic.Int32
	save := func(context.Context, Student) error { saves.Add(1); return nil }

	_, err := Import(t.Context(), []string{"Ada", "Grace", "   ", "Ken"}, save)
	if !errors.Is(err, ErrInvalidName) {
		t.Fatalf("Import with a blank name: error = %v, want one wrapping ErrInvalidName", err)
	}
	if !strings.Contains(err.Error(), "name 2") {
		t.Errorf("error %q should say which name: \"name 2\"", err)
	}
	if n := saves.Load(); n != 0 {
		t.Errorf("%d students were saved before validation failed. Validate first", n)
	}
}

func TestImportSaveError(t *testing.T) {
	errFull := errors.New("classroom full")
	save := func(ctx context.Context, s Student) error {
		if s.Name == "Ken" {
			return errFull
		}
		return nil
	}
	if _, err := Import(t.Context(), []string{"Ada", "Ken", "Rob"}, save); !errors.Is(err, errFull) {
		t.Errorf("Import error = %v, want the save error %v", err, errFull)
	}
}
