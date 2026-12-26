package nullcolumns

import (
	"database/sql"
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
		CREATE TABLE courses (id INTEGER PRIMARY KEY, title TEXT NOT NULL, description TEXT);
		INSERT INTO courses VALUES (1, 'Go Basics', 'Variables, loops, functions'), (2, 'Draft', NULL), (3, 'Empty', '');`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestGetCourse(t *testing.T) {
	db := newDB(t)

	c, err := GetCourse(t.Context(), db, 1)
	if err != nil || c.Description == nil || *c.Description != "Variables, loops, functions" {
		t.Errorf("GetCourse(1) = %+v, %v; want the description text", c, err)
	}

	c, err = GetCourse(t.Context(), db, 2)
	if err != nil {
		t.Fatalf("GetCourse(2) with a NULL description: %v\nScan cannot put NULL in a string, so the whole row fails instead of giving \"\"", err)
	}
	if c.Title != "Draft" || c.Description != nil {
		t.Errorf("GetCourse(2) = %+v; want Title Draft and a nil Description", c)
	}

	c, err = GetCourse(t.Context(), db, 3)
	if err != nil || c.Description == nil || *c.Description != "" {
		t.Errorf("GetCourse(3) = %+v, %v. An empty description is not NULL: want a pointer to \"\"", c, err)
	}
}
