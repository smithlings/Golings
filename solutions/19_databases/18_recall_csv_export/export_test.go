package csvexport

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

var (
	errSend  = errors.New("send upload: connection reset")
	errWrite = errors.New("write: disk full")
)

// upload behaves like a network upload: writes are buffered, and Close is
// where they are sent.
type upload struct {
	buf      strings.Builder
	writeErr error
	closeErr error
	closed   bool
}

func (u *upload) Write(p []byte) (int, error) {
	if u.writeErr != nil {
		return 0, u.writeErr
	}
	return u.buf.Write(p)
}

func (u *upload) Close() error {
	u.closed = true
	return u.closeErr
}

func newDB(t *testing.T, drop bool) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "courses.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if !drop {
		_, err = db.Exec(`CREATE TABLE courses (title TEXT, hours INTEGER);
			INSERT INTO courses VALUES ('Testing', 4), ('Generics', 6), ('Errors', 3)`)
		if err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestExport(t *testing.T) {
	tests := []struct {
		name      string
		noTable   bool
		writeErr  error
		closeErr  error
		wantText  string
		wantIs    []error
		wantNoErr bool
	}{
		{name: "all good", wantText: "Errors,3\nGenerics,6\nTesting,4\n", wantNoErr: true},
		{name: "upload fails on close", closeErr: errSend, wantText: "Errors,3\nGenerics,6\nTesting,4\n", wantIs: []error{errSend}},
		{name: "write and close fail", writeErr: errWrite, closeErr: errSend, wantIs: []error{errWrite, errSend}},
		{name: "write fails", writeErr: errWrite, wantIs: []error{errWrite}},
		{name: "query and close fail", noTable: true, closeErr: errSend, wantIs: []error{errSend}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := &upload{writeErr: tt.writeErr, closeErr: tt.closeErr}
			err := Export(t.Context(), newDB(t, tt.noTable), u)
			if !u.closed {
				t.Error("Export returned without closing the upload")
			}
			if tt.wantNoErr && err != nil {
				t.Errorf("Export = %v, want nil", err)
			}
			for _, want := range tt.wantIs {
				if !errors.Is(err, want) {
					t.Errorf("Export = %v, want an error that includes %q", err, want)
				}
			}
			if tt.wantText != "" && u.buf.String() != tt.wantText {
				t.Errorf("wrote %q, want %q", u.buf.String(), tt.wantText)
			}
			if tt.noTable && (err == nil || !strings.Contains(err.Error(), "no such table")) {
				t.Errorf("Export = %v with no courses table, want an error that includes the one from the query", err)
			}
		})
	}
}
