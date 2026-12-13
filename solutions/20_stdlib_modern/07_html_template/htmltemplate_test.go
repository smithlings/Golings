package htmltemplate

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	var b strings.Builder
	err := Render(&b, Comment{Author: "ada", Body: "Nice post!"})
	want := `<article><a href="/users/ada">ada</a><p>Nice post!</p></article>`
	if err != nil || b.String() != want {
		t.Errorf("Render = %q, %v; want %q", b.String(), err, want)
	}
}

func TestRenderEscapes(t *testing.T) {
	var b strings.Builder
	err := Render(&b, Comment{Author: "mallory", Body: `<script>steal(document.cookie)</script>`})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "<script>") {
		t.Errorf("the comment body was written as raw HTML:\n%s\nuse html/template", b.String())
	}
	if !strings.Contains(b.String(), "&lt;script&gt;") {
		t.Errorf("want the body escaped as text (&lt;script&gt;), got:\n%s", b.String())
	}
}
