package openinghours

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func newStore(t *testing.T) (*Store, context.Context) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1) // every :memory: connection is a separate database
	t.Cleanup(func() { db.Close() })
	// Whoever waits for a second connection while he holds the first gets an error.
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	s, err := New(ctx, db)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s, ctx
}

func save(t *testing.T, ctx context.Context, s *Store, p Pharmacy) {
	t.Helper()
	err := s.Save(ctx, p)
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Save(%q): %v. The pool of this test has one connection. Does Save use s.db while its transaction or its rows are open?", p.Name, err)
	}
	if err != nil {
		t.Fatalf("Save(%q): %v", p.Name, err)
	}
}

func check(t *testing.T, ctx context.Context, s *Store, want Pharmacy) {
	t.Helper()
	got, err := s.Get(ctx, want.Name)
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Get(%q): %v. The pool of this test has one connection. Does Get use s.db while its rows are open, or did a call before it leave something open?", want.Name, err)
	}
	if err != nil {
		t.Fatalf("Get(%q): %v", want.Name, err)
	}
	if got.Name != want.Name || !slices.Equal(got.Hours, want.Hours) {
		t.Errorf("Get(%q) returned\n%v, want\n%v", want.Name, got, want)
	}
}

var (
	lunch = []Span{
		{time.Monday, "08:00", "12:30"}, {time.Monday, "14:00", "18:30"},
		{time.Tuesday, "08:00", "12:30"}, {time.Tuesday, "14:00", "18:30"},
		{time.Saturday, "09:00", "13:00"},
	}
	night = []Span{
		{time.Friday, "22:00", "06:00"}, {time.Saturday, "22:00", "06:00"},
		{time.Sunday, "00:00", "00:00"}, {time.Monday, "09:00", "17:00"},
	}
)

func TestSaveAndGet(t *testing.T) {
	s, ctx := newStore(t)
	moon := Pharmacy{"Moon Pharmacy", lunch}
	station := Pharmacy{"Pharmacy at the station", night}
	save(t, ctx, s, moon)
	save(t, ctx, s, station)
	check(t, ctx, s, moon)
	check(t, ctx, s, station)
}

func TestNames(t *testing.T) {
	s, ctx := newStore(t)
	names := []string{"St John's Pharmacy", `The "Lion"`, "100 Years of Health", "100% Health", "Löwen-Apotheke"}
	for i, name := range names {
		save(t, ctx, s, Pharmacy{name, night[:i%4]})
	}
	for i, name := range names {
		check(t, ctx, s, Pharmacy{name, night[:i%4]})
	}
}

func TestAfterARestart(t *testing.T) {
	s, ctx := newStore(t)
	moon := Pharmacy{"Moon Pharmacy", lunch}
	save(t, ctx, s, moon)
	later, err := New(ctx, s.db)
	if err != nil {
		t.Fatalf("New, with a database that has a pharmacy: %v", err)
	}
	got, err := later.Get(ctx, moon.Name)
	if err != nil || !slices.Equal(got.Hours, moon.Hours) {
		t.Errorf("a pharmacy was saved, and a new Store with the same database returned\n%v and the error %v, want\n%v", got, err, moon)
	}
}

func TestNewHours(t *testing.T) {
	s, ctx := newStore(t)
	other := Pharmacy{"Harbour Pharmacy", lunch}
	save(t, ctx, s, other)
	for _, hours := range [][]Span{lunch, night, lunch[:1], nil, night} {
		p := Pharmacy{"Moon Pharmacy", hours}
		save(t, ctx, s, p)
		check(t, ctx, s, p)
	}
	check(t, ctx, s, other)
}

func TestNotFound(t *testing.T) {
	s, ctx := newStore(t)
	save(t, ctx, s, Pharmacy{"Moon Pharmacy", nil})
	check(t, ctx, s, Pharmacy{"Moon Pharmacy", nil})
	if _, err := s.Get(ctx, "Sun Pharmacy"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get of a pharmacy that was never saved returned the error %v, want one that wraps ErrNotFound", err)
	}
}

func TestGetDuringSave(t *testing.T) {
	s, ctx := newStore(t)
	save(t, ctx, s, Pharmacy{"Moon Pharmacy", lunch})
	// 400 calls can take longer than the limit of ctx on a busy computer, so each has its own.
	const limit = 5 * time.Second
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 100 {
			hours := lunch
			if i%2 == 0 {
				hours = night
			}
			ctx, cancel := context.WithTimeout(t.Context(), limit)
			err := s.Save(ctx, Pharmacy{"Moon Pharmacy", hours})
			cancel()
			if err != nil {
				t.Errorf("Save: %v", err)
				return
			}
		}
	})
	wg.Go(func() {
		for range 300 {
			ctx, cancel := context.WithTimeout(t.Context(), limit)
			p, err := s.Get(ctx, "Moon Pharmacy")
			cancel()
			if err != nil {
				t.Errorf("Get during a Save: %v", err)
				return
			}
			if !slices.Equal(p.Hours, lunch) && !slices.Equal(p.Hours, night) {
				t.Errorf("Get during a Save returned\n%v, want the old week or the new one:\n%v\n%v", p.Hours, lunch, night)
				return
			}
		}
	})
	wg.Wait()
}
