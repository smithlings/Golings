package injection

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
		CREATE TABLE students (name TEXT NOT NULL, email TEXT NOT NULL);
		INSERT INTO students VALUES
			('Ada', 'ada@example.com'),
			('Grace', 'grace@example.com'),
			('O''Brien', 'obrien@example.com');`)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestEmailsByName(t *testing.T) {
	db := newDB(t)
	got, err := EmailsByName(t.Context(), db, "Grace")
	if err != nil || !slices.Equal(got, []string{"grace@example.com"}) {
		t.Errorf(`EmailsByName("Grace") = %v, %v; want [grace@example.com]`, got, err)
	}
}

func TestEmailsByNameWithQuote(t *testing.T) {
	db := newDB(t)
	got, err := EmailsByName(t.Context(), db, "O'Brien")
	if err != nil || !slices.Equal(got, []string{"obrien@example.com"}) {
		t.Errorf(`EmailsByName("O'Brien") = %v, %v; want [obrien@example.com]: a quote in a real name breaks string-built SQL`, got, err)
	}
}

func TestEmailsByNameInjection(t *testing.T) {
	db := newDB(t)
	got, err := EmailsByName(t.Context(), db, "' OR '1'='1")
	if err != nil {
		t.Fatalf("EmailsByName with an attack string: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("the attack string matched %d students: %v; want none. Use a ? placeholder", len(got), got)
	}
}
