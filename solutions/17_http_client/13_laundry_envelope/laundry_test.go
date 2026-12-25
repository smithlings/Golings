package laundry

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// answers starts a server that gives every request the same answer.
func answers(t *testing.T, status int, body string) *Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)
	return &Client{BaseURL: s.URL, HTTP: s.Client()}
}

// checkData fails the test unless a call returned want and no error.
func checkData(t *testing.T, call, body string, got, want any, err error) {
	t.Helper()
	if e, ok := err.(*APIError); ok && e == nil {
		t.Errorf("%s returned an error that is not nil: a nil *APIError inside an error. The answer was %s", call, body)
	} else if err != nil {
		t.Errorf("%s returned the error %q, want %#v from the answer %s", call, err, want, body)
	} else if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %#v, want %#v from the answer %s", call, got, want, body)
	}
}

func TestMachinesAndCard(t *testing.T) {
	const (
		machines = `{"data": [{"number": 1, "free": true, "minutes": 0}, {"number": 2, "free": false, "minutes": 35}], "error": null, "meta": {"request_id": "req_81"}}`
		card     = `{"data": {"number": 7, "cents": 450}, "error": null, "meta": {"request_id": "req_82"}}`
	)
	var asked []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.Path)
		if strings.HasPrefix(r.URL.Path, "/cards/") {
			io.WriteString(w, card)
		} else {
			io.WriteString(w, machines)
		}
	}))
	defer s.Close()
	c := &Client{BaseURL: s.URL, HTTP: s.Client()}

	list, err := c.Machines(t.Context())
	checkData(t, "Machines", machines, list, []Machine{{1, true, 0}, {2, false, 35}}, err)
	one, err := c.Card(t.Context(), 7)
	checkData(t, "Card(7)", card, one, Card{7, 450}, err)
	if want := []string{"GET /machines", "GET /cards/7"}; !reflect.DeepEqual(asked, want) {
		t.Errorf("Machines and Card(7) sent %q, want %q", asked, want)
	}
}

// price is a type that only this test has.
type price struct {
	Program string
	Cents   int
}

// opens checks that Get returns want for this data.
func opens[T any](t *testing.T, data string, want T) {
	t.Helper()
	body := fmt.Sprintf(`{"data": %s, "error": null, "meta": {"request_id": "req_83"}}`, data)
	got, err := Get[T](t.Context(), answers(t, 200, body), "/any")
	checkData(t, fmt.Sprintf("Get[%T]", want), body, got, want, err)
}

func TestGetTakesAnyData(t *testing.T) {
	opens(t, `{"program": "wool", "cents": 280}`, price{"wool", 280})
	opens(t, `[{"program": "wool", "cents": 280}]`, []price{{"wool", 280}})
	opens(t, `{"wool": 280}`, map[string]int{"wool": 280})
	opens(t, `"open"`, "open")
}

func TestZeroValuesAreData(t *testing.T) {
	opens(t, `[]`, []Machine{})
	opens(t, `{"number": 0, "cents": 0}`, Card{})
	opens(t, `0`, 0)
	opens(t, `false`, false)
}

// text returns what err says, also for a nil error.
func text(err error) string {
	if err == nil {
		return "no error"
	}
	return fmt.Sprintf("the error %q", err)
}

func TestErrorFromTheCompany(t *testing.T) {
	for _, tt := range []struct {
		status        int
		code, message string
	}{
		{404, "no_such_card", "Card 7 is not known"},
		{503, "closed", "Back at 6"},
		{200, "closed", "Back at 6"},
		{200, "", ""},
	} {
		body := fmt.Sprintf(`{"data": null, "error": {"code": %q, "message": %q}, "meta": {"request_id": "req_84"}}`, tt.code, tt.message)
		c := answers(t, tt.status, body)
		_, getErr := Get[int](t.Context(), c, "/any")
		_, machinesErr := c.Machines(t.Context())
		_, cardErr := c.Card(t.Context(), 7)
		for _, call := range []struct {
			name string
			err  error
		}{{"Get[int]", getErr}, {"Machines", machinesErr}, {"Card(7)", cardErr}} {
			sent := fmt.Sprintf("status %d with %s", tt.status, body)
			apiErr, ok := errors.AsType[*APIError](call.err)
			if !ok || apiErr == nil {
				t.Errorf("%s returned %s, want an *APIError. The answer was %s", call.name, text(call.err), sent)
				continue
			}
			if want := (APIError{tt.code, tt.message, tt.status, "req_84"}); *apiErr != want {
				t.Errorf("%s returned the *APIError %+v, want %+v. The answer was %s", call.name, *apiErr, want, sent)
			}
			for _, part := range []string{tt.code, tt.message, "req_84"} {
				if !strings.Contains(call.err.Error(), part) {
					t.Errorf("%s returned %s, want %q in its text", call.name, text(call.err), part)
				}
			}
		}
	}
}

// fails checks that Get returns an error with part in its text, and no *APIError.
func fails[T any](t *testing.T, status int, body, part string) {
	t.Helper()
	got, err := Get[T](t.Context(), answers(t, status, body), "/any")
	call := fmt.Sprintf("Get[%T]", got)
	sent := fmt.Sprintf("status %d with %s", status, body)
	if err == nil {
		t.Errorf("%s = %#v and no error, want an error. The answer was %s", call, got, sent)
		return
	}
	if _, ok := errors.AsType[*APIError](err); ok {
		t.Errorf("%s returned an *APIError, and the company sent no error. The answer was %s", call, sent)
		return
	}
	if !strings.Contains(err.Error(), part) {
		t.Errorf("%s returned %s, want %q in its text. The answer was %s", call, text(err), part, sent)
	}
}

func TestNoData(t *testing.T) {
	for _, body := range []string{
		`{"data": null, "error": null, "meta": {"request_id": "req_85"}}`,
		`{"data": null, "meta": {"request_id": "req_85"}}`,
		`{"error": null, "meta": {"request_id": "req_85"}}`,
		`{"meta": {"request_id": "req_85"}}`,
	} {
		fails[[]Machine](t, 200, body, "req_85")
		fails[Card](t, 200, body, "req_85")
		fails[int](t, 200, body, "req_85")
	}
}

func TestStatusWithoutAnError(t *testing.T) {
	fails[Card](t, 500, `{"data": {"number": 7, "cents": 450}, "error": null, "meta": {"request_id": "req_86"}}`, "500")
	fails[[]Machine](t, 502, `{"data": null, "error": null, "meta": {"request_id": "req_86"}}`, "502")
	fails[Card](t, 404, `{}`, "404")
}

func TestAnswerThatIsNoJSON(t *testing.T) {
	fails[[]Machine](t, 503, "<html><h1>Service Unavailable</h1></html>", "503")
	fails[Card](t, 502, "", "502")
	fails[Card](t, 200, "<html><h1>Please sign in to the wifi</h1></html>", "200")
}
