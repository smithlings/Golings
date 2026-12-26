package c09

import (
	"context"
	"errors"
	"html/template"
	"net/http/httptest"
	"testing"
)

type store struct{ err error }

func (s store) Lessons(context.Context, string) ([]string, error) {
	return []string{"Maths", "Music"}, s.err
}

type Site struct {
	store store
	pages *template.Template
}

func TestFailuresGetA500(t *testing.T) {
	parse := func(text string) *template.Template {
		return template.Must(template.New("timetable.html").Parse(text))
	}
	for _, tt := range []struct {
		site Site
		code int
		body string
	}{
		{Site{store{}, parse("{{range .}}{{.}} {{end}}")}, 200, "Maths Music "},
		{Site{store{errors.New("database is away")}, parse("")}, 500, "Please try again.\n"},
		{Site{store{}, parse("half a page {{index . 9}}")}, 500, "Please try again.\n"},
	} {
		w := httptest.NewRecorder()
		tt.site.Timetable(w, httptest.NewRequest("GET", "/classes/4b", nil))
		if w.Code != tt.code || w.Body.String() != tt.body {
			t.Errorf("got %d %q, want %d %q", w.Code, w.Body, tt.code, tt.body)
		}
	}
}
