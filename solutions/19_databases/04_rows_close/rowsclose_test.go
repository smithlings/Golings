package rowsclose

import (
	"database/sql"
	"slices"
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
		CREATE TABLE courses (id INTEGER PRIMARY KEY, title TEXT NOT NULL, hours INTEGER NOT NULL);
		INSERT INTO courses (title, hours) VALUES
			('Go Basics', 4), ('Slices and Maps', 3), ('Interfaces', 5), ('Generics', 6);`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestTitlesWithinBudget(t *testing.T) {
	db := newDB(t)
	got, err := TitlesWithinBudget(t.Context(), db, 10)
	want := []string{"Go Basics", "Slices and Maps"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("TitlesWithinBudget(10) = %v, %v; want %v", got, err, want)
	}
	if inUse := db.Stats().InUse; inUse != 0 {
		t.Errorf("%d connection(s) still in use after the function returned: defer rows.Close()", inUse)
	}
}

func TestTitlesWithinBudgetAll(t *testing.T) {
	db := newDB(t)
	got, err := TitlesWithinBudget(t.Context(), db, 100)
	if err != nil || len(got) != 4 {
		t.Errorf("TitlesWithinBudget(100) = %v, %v; want all 4 titles", got, err)
	}
}
