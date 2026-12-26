package c06

import (
	"net/http"
)

func NewSite() *Site {
	menu := make([]Link, 0, 10)
	menu = append(menu, Link{"News", "/news"}, Link{"Lunch", "/lunch"}, Link{"Clubs", "/clubs"})
	return &Site{base: Page{School: "Hill School", Menu: menu}}
}

func (s *Site) Marks(w http.ResponseWriter, r *http.Request) {
	page := s.base // a copy, so the title below stays on this page
	page.Title = "Marks"
	if s.user(r).Teacher {
		page.Menu = append(page.Menu, Link{"Enter marks", "/marks/new"})
	} else {
		page.Menu = append(page.Menu, Link{"My children", "/children"})
	}
	s.draw(w, "marks.html", page)
}
