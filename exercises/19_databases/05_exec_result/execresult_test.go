package execresult

import (
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

func newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	_, err = db.ExecContext(t.Context(), `
		CREATE TABLE courses (id INTEGER PRIMARY KEY, title TEXT NOT NULL);
		INSERT INTO courses (id, title) VALUES (10, 'Go Basics');`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestAddCourse(t *testing.T) {
	db := newDB(t)
	id, err := AddCourse(t.Context(), db, "Testing in Go")
	if err != nil || id != 11 {
		t.Fatalf("AddCourse = %d, %v; want the new row's id 11, nil", id, err)
	}
	id, err = AddCourse(t.Context(), db, "Concurrency")
	if err != nil || id != 12 {
		t.Fatalf("second AddCourse = %d, %v; want the new row's id 12, nil", id, err)
	}
	var title string
	db.QueryRowContext(t.Context(), "SELECT title FROM courses WHERE id = 12").Scan(&title)
	if title != "Concurrency" {
		t.Errorf("title of row 12 = %q, want %q", title, "Concurrency")
	}
}

func TestRenameCourse(t *testing.T) {
	db := newDB(t)
	if err := RenameCourse(t.Context(), db, 10, "Go Fundamentals"); err != nil {
		t.Fatalf("RenameCourse(10): %v", err)
	}
	var title string
	db.QueryRowContext(t.Context(), "SELECT title FROM courses WHERE id = 10").Scan(&title)
	if title != "Go Fundamentals" {
		t.Errorf("title after rename = %q, want %q", title, "Go Fundamentals")
	}

	err := RenameCourse(t.Context(), db, 404, "Ghost")
	if !errors.Is(err, ErrCourseNotFound) {
		t.Errorf("RenameCourse(404) = %v; want an error wrapping ErrCourseNotFound", err)
	}
}
