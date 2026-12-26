package notesapp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrNotFound means the note does not exist or belongs to someone else.
// Handlers answer both with 404, so nobody can probe for other people's
// note IDs.
var ErrNotFound = errors.New("note not found")

// Note is one note as stored.
type Note struct {
	ID      int64
	Owner   string
	Title   string
	Body    string
	Created time.Time
}

// Store keeps notes in SQLite. Every method takes the owner, so a query
// can never reach another user's notes.
type Store struct{ db *sql.DB }

const schema = `CREATE TABLE IF NOT EXISTS notes (
	id      INTEGER PRIMARY KEY,
	owner   TEXT NOT NULL,
	title   TEXT NOT NULL,
	body    TEXT NOT NULL,
	created INTEGER NOT NULL
)`

// NewStore creates the notes table if it does not exist yet.
func NewStore(ctx context.Context, db *sql.DB) (*Store, error) {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, fmt.Errorf("create schema: %w", err)
	}
	return &Store{db: db}, nil
}

// Add stores a new note and returns it with its ID.
func (s *Store) Add(ctx context.Context, owner, title, body string) (Note, error) {
	n := Note{Owner: owner, Title: title, Body: body, Created: time.Now().UTC().Truncate(time.Second)}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO notes (owner, title, body, created) VALUES (?, ?, ?, ?)`,
		n.Owner, n.Title, n.Body, n.Created.Unix())
	if err != nil {
		return Note{}, fmt.Errorf("insert note: %w", err)
	}
	if n.ID, err = res.LastInsertId(); err != nil {
		return Note{}, fmt.Errorf("insert note: %w", err)
	}
	return n, nil
}

// List returns the owner's notes, newest first.
func (s *Store) List(ctx context.Context, owner string) ([]Note, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, owner, title, body, created FROM notes WHERE owner = ? ORDER BY id DESC`, owner)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()
	var notes []Note
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, fmt.Errorf("list notes: %w", err)
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return notes, nil
}

// Get returns one of the owner's notes.
func (s *Store) Get(ctx context.Context, owner string, id int64) (Note, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, owner, title, body, created FROM notes WHERE id = ? AND owner = ?`, id, owner)
	n, err := scanNote(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, fmt.Errorf("note %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return Note{}, fmt.Errorf("note %d: %w", id, err)
	}
	return n, nil
}

// Delete removes one of the owner's notes.
func (s *Store) Delete(ctx context.Context, owner string, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM notes WHERE id = ? AND owner = ?`, id, owner)
	if err != nil {
		return fmt.Errorf("delete note %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("delete note %d: %w", id, err)
	} else if n == 0 {
		return fmt.Errorf("delete note %d: %w", id, ErrNotFound)
	}
	return nil
}

// scanNote reads one row from either *sql.Row or *sql.Rows.
func scanNote(row interface{ Scan(...any) error }) (Note, error) {
	var n Note
	var created int64
	if err := row.Scan(&n.ID, &n.Owner, &n.Title, &n.Body, &created); err != nil {
		return Note{}, err
	}
	n.Created = time.Unix(created, 0).UTC()
	return n, nil
}
