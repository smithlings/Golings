package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	_ "modernc.org/sqlite"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	// A file in a temporary directory, so every connection sees the same data.
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "courses.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := New(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCreateAndGet(t *testing.T) {
	s := newStore(t)
	created, err := s.Create(t.Context(), Course{Title: "Generics", Level: "advanced", Hours: 6})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("Create returned ID 0. Set it from LastInsertId")
	}
	got, err := s.Get(t.Context(), created.ID)
	if err != nil || got != created {
		t.Errorf("Get(%d) = %+v, %v; want %+v", created.ID, got, err, created)
	}
}

func TestGetMissing(t *testing.T) {
	s := newStore(t)
	if _, err := s.Get(t.Context(), 7); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(7) on an empty store = %v; want an error wrapping ErrNotFound", err)
	}
}

func TestByLevel(t *testing.T) {
	s := newStore(t)
	for _, c := range []Course{
		{Title: "Slices", Level: "beginner", Hours: 3},
		{Title: "Channels", Level: "intermediate", Hours: 4},
		{Title: "Basics", Level: "beginner", Hours: 2},
	} {
		if _, err := s.Create(t.Context(), c); err != nil {
			t.Fatalf("Create(%q): %v", c.Title, err)
		}
	}
	got, err := s.ByLevel(t.Context(), "beginner")
	if err != nil {
		t.Fatalf("ByLevel: %v", err)
	}
	titles := make([]string, len(got))
	for i, c := range got {
		titles[i] = c.Title
	}
	if want := []string{"Basics", "Slices"}; !slices.Equal(titles, want) {
		t.Errorf("ByLevel(beginner) titles = %v, want %v ordered by title", titles, want)
	}

	none, err := s.ByLevel(t.Context(), "expert")
	if err != nil || len(none) != 0 {
		t.Errorf("ByLevel(expert) = %v, %v; want no courses and no error", none, err)
	}
}

func TestByLevelInjection(t *testing.T) {
	s := newStore(t)
	s.Create(t.Context(), Course{Title: "Basics", Level: "beginner", Hours: 2})
	got, err := s.ByLevel(t.Context(), "x' OR '1'='1")
	if err != nil || len(got) != 0 {
		t.Errorf("ByLevel with an attack string = %v, %v; want nothing: use placeholders", got, err)
	}
}
