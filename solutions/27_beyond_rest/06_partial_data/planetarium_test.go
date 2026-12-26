package partialdata

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// answers starts a server that gives every query the same answer.
func answers(t *testing.T, status int, body string) *Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)
	return &Client{URL: s.URL, HTTP: s.Client()}
}

type visitors struct {
	Adults   *int
	Children *int
}

func TestAsk(t *testing.T) {
	const (
		seats = `{"message": "till is offline", "path": ["adults"]}`
		typo  = `{"message": "Cannot query field \"adult\" on type \"Query\"."}`
	)
	for _, tt := range []struct {
		name   string
		status int
		body   string
		want   visitors
		errs   int
	}{
		{"data only", 200, `{"data": {"adults": 12, "children": 0}}`, visitors{new(12), new(0)}, 0},
		{"an empty list of errors", 200, `{"data": {"adults": 12, "children": 3}, "errors": []}`, visitors{new(12), new(3)}, 0},
		{"data and an error", 200, `{"data": {"adults": null, "children": 3}, "errors": [` + seats + `]}`, visitors{nil, new(3)}, 1},
		{"data is null", 200, `{"data": null, "errors": [` + seats + `, ` + seats + `]}`, visitors{}, 2},
		{"no data", 200, `{"errors": [` + typo + `]}`, visitors{}, 1},
		{"no data, and status 400", 400, `{"errors": [` + typo + `]}`, visitors{}, 1},
	} {
		got, err := Ask[visitors](t.Context(), answers(t, tt.status, tt.body), `{ adults children }`)
		if !reflect.DeepEqual(got, tt.want) {
			g, _ := json.Marshal(got)
			w, _ := json.Marshal(tt.want)
			t.Errorf("%s: Ask returned the data %s, want %s. The answer was %s", tt.name, g, w, tt.body)
		}
		if tt.errs == 0 {
			if err != nil {
				t.Errorf("%s: Ask returned the error %q, want none. The answer was %s", tt.name, err, tt.body)
			}
			continue
		}
		q, ok := errors.AsType[*QueryError](err)
		if !ok || len(q.Errors) != tt.errs {
			t.Errorf("%s: Ask returned the error %v, want a *QueryError with %d errors. The answer was %s", tt.name, err, tt.errs, tt.body)
		}
	}
}

func TestAskWithoutAnAnswer(t *testing.T) {
	for _, tt := range []struct {
		status     int
		body, want string
	}{
		{502, "<html><h1>Bad Gateway</h1></html>", "502"},
		{200, `{}`, "200"},
		{503, `{"data": null, "errors": []}`, "503"},
	} {
		_, err := Ask[visitors](t.Context(), answers(t, tt.status, tt.body), `{ adults children }`)
		if err == nil {
			t.Errorf("status %d with %s: Ask returned no error", tt.status, tt.body)
			continue
		}
		if _, ok := errors.AsType[*QueryError](err); ok {
			t.Errorf("status %d with %s: Ask returned a *QueryError, and the answer has no errors in it", tt.status, tt.body)
		}
		if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("status %d with %s: Ask returned %q, want the status in its text", tt.status, tt.body, err)
		}
	}
}

func TestTonight(t *testing.T) {
	const (
		shows   = `"shows": [{"title": "Saturn", "seats": 14}, {"title": "Comets", "seats": 0}]`
		noSeats = `"shows": [{"title": "Saturn", "seats": null}, {"title": "Comets", "seats": 0}]`
		till    = `{"message": "till is offline", "path": ["shows", 0, "seats"]}`
		staff   = `{"message": "no answer from the staff list", "path": ["guide", "name"]}`
		staff2  = `{"message": "no answer from the staff list", "path": ["guide"]}`
	)
	all := []Show{{"Saturn", new(14)}, {"Comets", new(0)}}
	some := []Show{{"Saturn", nil}, {"Comets", new(0)}}
	for _, tt := range []struct {
		name, body string
		want       Evening
	}{
		{"everything came", `{"data": {` + shows + `, "guide": {"name": "Vera"}}}`, Evening{all, "Vera"}},
		{"an evening without a guide", `{"data": {` + shows + `, "guide": null}}`, Evening{all, "nobody"}},
		{"the guide's name failed", `{"data": {` + shows + `, "guide": null}, "errors": [` + staff + `]}`, Evening{all, "ask at the desk"}},
		{"the guide failed", `{"data": {` + shows + `, "guide": null}, "errors": [` + staff2 + `]}`, Evening{all, "ask at the desk"}},
		{"some seats failed", `{"data": {` + noSeats + `, "guide": {"name": "Vera"}}, "errors": [` + till + `]}`, Evening{some, "Vera"}},
		{"some seats failed, no guide", `{"data": {` + noSeats + `, "guide": null}, "errors": [` + till + `]}`, Evening{some, "nobody"}},
		{"seats and guide failed", `{"data": {` + noSeats + `, "guide": null}, "errors": [` + till + `, ` + staff + `]}`, Evening{some, "ask at the desk"}},
		{"no shows today", `{"data": {"shows": [], "guide": null}}`, Evening{[]Show{}, "nobody"}},
	} {
		got, err := Tonight(t.Context(), answers(t, 200, tt.body))
		if err != nil {
			t.Errorf("%s: Tonight returned the error %q, want an evening. The answer was %s", tt.name, err, tt.body)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			g, _ := json.Marshal(got)
			w, _ := json.Marshal(tt.want)
			t.Errorf("%s: Tonight = %s, want %s. The answer was %s", tt.name, g, w, tt.body)
		}
	}
}

// An error without a path says nothing about the guide, so both texts are fine.
func TestErrorWithoutAPath(t *testing.T) {
	t.Log("the answer of this test has an error without a path")
	got, err := Tonight(t.Context(), answers(t, 200,
		`{"data": {"shows": [], "guide": null}, "errors": [{"message": "the server is very busy"}]}`))
	if err != nil || (got.Guide != "nobody" && got.Guide != "ask at the desk") {
		t.Errorf("Tonight = %+v, %v, want an evening with nobody or ask at the desk", got, err)
	}
}

func TestTonightWithoutShows(t *testing.T) {
	for _, body := range []string{
		`{"data": {"shows": null, "guide": {"name": "Vera"}}, "errors": [{"message": "plan is locked", "path": ["shows"]}]}`,
		`{"data": null, "errors": [{"message": "plan is locked", "path": ["shows", 0, "title"]}]}`,
		`{"errors": [{"message": "Cannot query field \"shows\" on type \"Query\"."}]}`,
	} {
		got, err := Tonight(t.Context(), answers(t, 200, body))
		if q, ok := errors.AsType[*QueryError](err); !ok || len(q.Errors) != 1 {
			t.Errorf("Tonight = %+v, %v, want an error that wraps the *QueryError. The answer was %s", got, err, body)
		}
	}
	if _, err := Tonight(t.Context(), answers(t, 502, "<html></html>")); err == nil {
		t.Error("the server answered 502 without JSON, and Tonight returned no error")
	}
}
