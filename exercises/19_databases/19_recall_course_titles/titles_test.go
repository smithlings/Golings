package titles

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	_ "modernc.org/sqlite"
)

func newDB(t *testing.T, inserts string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "courses.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`CREATE TABLE courses (title TEXT);` + inserts); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestTitles(t *testing.T) {
	tests := []struct {
		name    string
		inserts string
		want    []string
	}{
		{"three", `INSERT INTO courses VALUES ('Testing'), ('Generics'), ('Errors')`, []string{"Errors", "Generics", "Testing"}},
		{"one", `INSERT INTO courses VALUES ('Errors')`, []string{"Errors"}},
		{"empty", ``, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Titles(context.Background(), newDB(t, tt.inserts))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Titles = %q (%d items), want %q (%d items)", got, len(got), tt.want, len(tt.want))
			}
		})
	}
}

func TestTitlesMissingTable(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if got, err := Titles(context.Background(), db); err == nil {
		t.Errorf("Titles on a database without the table = %q, nil; want an error", got)
	}
}
