package c06

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type Link struct{ Text, Path string }

type Page struct {
	School, Title string
	Menu          []Link
}

type user struct{ Teacher bool }

type Site struct{ base Page }

func (*Site) user(r *http.Request) user { return user{r.Header.Get("Teacher") != ""} }

// draw starts with the title. The test's writer lets another visitor in at that moment.
func (*Site) draw(w http.ResponseWriter, _ string, p Page) {
	w.Write([]byte(p.Title + ": "))
	w.Write([]byte(p.Menu[len(p.Menu)-1].Text))
}

type pause struct {
	*httptest.ResponseRecorder
	then func()
}

func (p *pause) Write(b []byte) (int, error) {
	n, err := p.ResponseRecorder.Write(b)
	if then := p.then; then != nil {
		p.then = nil
		then()
	}
	return n, err
}

func TestTheTeacherGetsTheParentsLink(t *testing.T) {
	s := NewSite()
	teacher := httptest.NewRequest("GET", "/marks", nil)
	teacher.Header.Set("Teacher", "yes")
	w := &pause{httptest.NewRecorder(), func() {
		s.Marks(httptest.NewRecorder(), httptest.NewRequest("GET", "/marks", nil))
	}}
	s.Marks(w, teacher)
	if got := w.Body.String(); got != "Marks: My children" {
		t.Errorf("the teacher got %q, want the link of the parent", got)
	}
	if s.base.Title != "" || len(s.base.Menu) != 3 {
		t.Errorf("the base page changed: %+v", s.base)
	}
}
