// This exercise combines database/sql with structs and methods (chapter
// 06), wrapped errors (chapter 10) and context.
//
// A small store wraps *sql.DB in methods that take and return Course
// values, so the rest of the program never writes SQL. It is a plain
// struct. If a caller later needs a fake, that caller can declare an
// interface.
//
//	type Store struct{ db *sql.DB }
//	func (s *Store) Get(ctx context.Context, id int64) (Course, error)
//
// Everything from this chapter applies.
//
// Ask yourself: Why should callers of Store never see any SQL?
//
// Done when:
//
//   - Create, on a Store from New, returns the Course with its new ID set.
//   - Get returns that course again, or an error wrapping ErrNotFound.
//   - ByLevel returns the courses at that level, ordered by title.
//   - When there are none, or the level is an attack string, ByLevel returns
//     no courses and no error.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

type Course struct {
	ID    int64
	Title string
	Level string // "beginner", "intermediate" or "advanced"
	Hours int
}

const schema = `CREATE TABLE IF NOT EXISTS courses (
	id    INTEGER PRIMARY KEY,
	title TEXT NOT NULL,
	level TEXT NOT NULL,
	hours INTEGER NOT NULL
)`

type Store struct {
	db *sql.DB
}

// New creates the schema if needed and returns a Store.
func New(ctx context.Context, db *sql.DB) (*Store, error) {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Create(ctx context.Context, c Course) (Course, error) {
	res, err := s.db.ExecContext(ctx,
		"INSERT INTO courses (title, level, hours) VALUES (?, ?, ?)", c.Title, c.Level, c.Hours)
	if err != nil {
		return Course{}, fmt.Errorf("create course %q: %w", c.Title, err)
	}
	c.ID, err = res.LastInsertId()
	if err != nil {
		return Course{}, fmt.Errorf("create course %q: %w", c.Title, err)
	}
	return c, nil
}

func (s *Store) Get(ctx context.Context, id int64) (Course, error) {
	c := Course{ID: id}
	err := s.db.QueryRowContext(ctx,
		"SELECT title, level, hours FROM courses WHERE id = ?", id).Scan(&c.Title, &c.Level, &c.Hours)
	if errors.Is(err, sql.ErrNoRows) {
		return Course{}, fmt.Errorf("course %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return Course{}, fmt.Errorf("course %d: %w", id, err)
	}
	return c, nil
}

func (s *Store) ByLevel(ctx context.Context, level string) ([]Course, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, title, level, hours FROM courses WHERE level = ? ORDER BY title", level)
	if err != nil {
		return nil, fmt.Errorf("courses at level %q: %w", level, err)
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.Title, &c.Level, &c.Hours); err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}
	return courses, rows.Err()
}
