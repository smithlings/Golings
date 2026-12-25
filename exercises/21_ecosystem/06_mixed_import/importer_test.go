package importer

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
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
		t.Errorf("%d students were saved although a name was invalid, want 0", n)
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

func TestImportCancelsSaves(t *testing.T) {
	errFull := errors.New("classroom full")
	// Ken fails at once. The others take a minute unless they are cancelled.
	save := func(ctx context.Context, s Student) error {
		if s.Name == "Ken" {
			return errFull
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Minute):
			return nil
		}
	}
	for _, tt := range []struct {
		name  string
		names []string
		want  error
		took  time.Duration
	}{
		{"another save fails", []string{"Ada", "Ken", "Rob"}, errFull, 0},
		{"the caller's 1s deadline passes", []string{"Ada", "Rob"}, context.DeadlineExceeded, time.Second},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()
				start := time.Now()
				_, err := Import(ctx, tt.names, save)
				if !errors.Is(err, tt.want) {
					t.Errorf("Import error = %v, want %v", err, tt.want)
				}
				if took := time.Since(start); took != tt.took {
					t.Errorf("Import returned after %v, want %v: the saves still running were not cancelled", took, tt.took)
				}
			})
		})
	}
}
