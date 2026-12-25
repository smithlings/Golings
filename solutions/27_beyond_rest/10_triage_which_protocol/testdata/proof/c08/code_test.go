package c08

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	graphql "github.com/graph-gophers/graphql-go"
)

func TestShortQueryAsksThousandsOfTimes(t *testing.T) {
	const rounds = 3
	q := "{author(id:1){" + strings.Repeat("books{authors{", rounds) + "name" + strings.Repeat("}}", rounds) + "}}"
	body := fmt.Sprintf(`{"query": %q}`, q)
	if len(body) > 90 {
		t.Errorf("the request has %d bytes", len(body))
	}
	c := &Catalogue{}
	w := httptest.NewRecorder()
	Handler(c).ServeHTTP(w, httptest.NewRequest("POST", "/graphql", strings.NewReader(body)))
	if got := c.questions.Load(); got < 4_000 {
		t.Errorf("%d bytes led to %d questions, want more than 4,000. Answer: %.200s", len(body), got, w.Body)
	}

	limited := &Catalogue{}
	s := graphql.MustParseSchema(schema, &query{limited}, graphql.MaxDepth(6))
	if r := s.Exec(t.Context(), q, "", nil); len(r.Errors) == 0 || limited.questions.Load() != 0 {
		t.Errorf("with MaxDepth: errors %v, %d questions, want an error and none", r.Errors, limited.questions.Load())
	}
}
