package handlerdeps

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func list(t *testing.T, h http.Handler) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/notes", nil))
	return rec.Body.String()
}

func add(h http.Handler, text string) {
	req := httptest.NewRequest(http.MethodPost, "/notes", strings.NewReader("text="+text))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(httptest.NewRecorder(), req)
}

func TestSeededStore(t *testing.T) {
	app := NewApp(NewStore("buy milk")).Routes()
	if got := list(t, app); got != "<ul><li>buy milk</li></ul>" {
		t.Errorf("GET /notes = %q, want the note from the store passed to NewApp. The handlers read a package-level store; keep the store NewApp receives in a field of App and make the handlers methods that use it", got)
	}
}

func TestAppsDoNotShare(t *testing.T) {
	work, home := NewStore(), NewStore()
	a, b := NewApp(work).Routes(), NewApp(home).Routes()
	add(a, "ship+release")
	if got := list(t, b); got != "<ul></ul>" {
		t.Errorf("app b lists %q after a note was added to app a: the apps share a store. A package-level variable is one store for the whole process", got)
	}
	if got := work.All(); len(got) != 1 || got[0] != "ship release" {
		t.Errorf("the store passed to NewApp holds %q, want [ship release]", got)
	}
}
