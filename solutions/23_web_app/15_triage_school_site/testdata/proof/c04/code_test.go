package c04

import (
	"database/sql"
	"html/template"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

type Results struct {
	Words  string
	Titles []string
}

type Site struct{ db *sql.DB }

var pages = template.Must(template.New("search.html").Parse(`Results for {{.Words}}:{{range .Titles}} [{{.}}]{{end}}`))

func (s *Site) draw(w io.Writer, name string, data any) { pages.ExecuteTemplate(w, name, data) }

func TestHostileWordsStayWords(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "school.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE news (title TEXT, day TEXT);
		INSERT INTO news VALUES ('Summer fair', '2026-06-01'), ('It''s snowing', '2026-01-10')`); err != nil {
		t.Fatal(err)
	}
	for q, want := range map[string]string{
		"fair":                          "Results for fair: [Summer fair]",
		"it's":                          "Results for it&#39;s: [It&#39;s snowing]",
		"' OR 1=1; DROP TABLE news; --": "Results for &#39; OR 1=1; DROP TABLE news; --:",
		"<script>":                      "Results for &lt;script&gt;:",
		"%":                             "Results for %: [Summer fair] [It&#39;s snowing]",
	} {
		r := httptest.NewRequest("GET", "/search", nil)
		query := r.URL.Query()
		query.Set("q", q)
		r.URL.RawQuery = query.Encode()
		w := httptest.NewRecorder()
		(&Site{db}).Search(w, r)
		if got := strings.TrimSpace(w.Body.String()); w.Code != 200 || got != want {
			t.Errorf("q=%s gives %d %q, want %q", q, w.Code, got, want)
		}
	}
}
