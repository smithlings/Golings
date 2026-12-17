package queryrow

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1) // every :memory: connection is a separate database
	t.Cleanup(func() { db.Close() })
	_, err = db.ExecContext(t.Context(), `
		CREATE TABLE courses (id INTEGER PRIMARY KEY, title TEXT NOT NULL);
		INSERT INTO courses (id, title) VALUES (1, 'Go Fundamentals'), (2, 'Concurrency in Go');`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestCourseTitle(t *testing.T) {
	db := newDB(t)
	got, err := CourseTitle(t.Context(), db, 2)
	if err != nil || got != "Concurrency in Go" {
		t.Errorf("CourseTitle(2) = %q, %v; want %q, nil", got, err, "Concurrency in Go")
	}
}

func TestCourseTitleMissing(t *testing.T) {
	db := newDB(t)
	_, err := CourseTitle(t.Context(), db, 99)
	if !errors.Is(err, ErrCourseNotFound) {
		t.Fatalf("CourseTitle(99) error = %v; want one that wraps ErrCourseNotFound", err)
	}
	if !strings.Contains(err.Error(), "99") {
		t.Errorf("error %q should mention the id 99", err)
	}
}

func TestCourseTitleBrokenDB(t *testing.T) {
	db := newDB(t)
	db.Close()
	_, err := CourseTitle(t.Context(), db, 1)
	if err == nil || errors.Is(err, ErrCourseNotFound) {
		t.Errorf("on a closed database the error = %v; want a real error, not ErrCourseNotFound", err)
	}
	if !errors.Is(err, sql.ErrConnDone) && !strings.Contains(err.Error(), "closed") {
		t.Errorf("error %q lost the original cause, want errors.Is to still find it", err)
	}
}
