package openinghours

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"database/sql"
	"slices"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestOpenAt(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()
	s, err := New(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []Pharmacy{
		{"Night", []Span{{time.Friday, "22:00", "06:00"}, {time.Saturday, "22:00", "06:00"}}},
		{"Lunch", []Span{{time.Monday, "08:00", "12:30"}, {time.Monday, "14:00", "18:30"}}},
		{"Always", []Span{{time.Sunday, "00:00", "00:00"}, {time.Monday, "00:00", "00:00"}}},
		{"Rebuilt", []Span{{time.Monday, "08:00", "18:00"}}},
		{"Rebuilt", nil},
	} {
		if err := s.Save(t.Context(), p); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		day   time.Weekday
		clock string
		want  []string
	}{
		{time.Monday, "07:59", []string{"Always"}},
		{time.Monday, "08:00", []string{"Always", "Lunch"}},
		{time.Monday, "12:30", []string{"Always"}},
		{time.Monday, "14:00", []string{"Always", "Lunch"}},
		{time.Tuesday, "00:00", nil},
		{time.Friday, "05:00", nil},
		{time.Friday, "23:00", []string{"Night"}},
		{time.Saturday, "05:59", []string{"Night"}},
		{time.Saturday, "06:00", nil},
		{time.Sunday, "02:00", []string{"Always", "Night"}},
		{time.Sunday, "23:59", []string{"Always"}},
	} {
		got, err := s.OpenAt(t.Context(), tt.day, tt.clock)
		if err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("OpenAt(%v, %s) = %q, %v, want %q", tt.day, tt.clock, got, err, tt.want)
		}
	}
}
