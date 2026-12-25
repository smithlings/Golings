package c03

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type Site struct{}

func (*Site) check(string, string) (string, bool)     { return "ada", true }
func (*Site) begin(http.ResponseWriter, string)       {}
func (*Site) draw(w io.Writer, name string, data any) {}

func TestSignInLeavesTheSite(t *testing.T) {
	for next, host := range map[string]string{
		"/marks":               "school.example",
		"https://evil.invalid": "school.example",
		"//evil.invalid/marks": "evil.invalid",
	} {
		r := httptest.NewRequest("POST", "https://school.example/signin", strings.NewReader(url.Values{"next": {next}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		(&Site{}).SignIn(w, r)
		to, err := r.URL.Parse(w.Header().Get("Location"))
		if err != nil || to.Host != host {
			t.Errorf("next=%s leads to %v, %v; want the host %s", next, to, err, host)
		}
	}
}
