package openapifromroutes

import (
	"encoding/json"
	"fmt"
	"maps"
	"mime"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/jsonschema-go/jsonschema"
)

func newBoatHire(t *testing.T) []Route {
	t.Helper()
	routes, err := BoatHire()
	if err != nil {
		t.Fatalf("BoatHire: %v", err)
	}
	return routes
}

func mustHandler(t *testing.T, routes []Route) http.Handler {
	t.Helper()
	h, err := Handler(routes)
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}
	return h
}

func sendRequest(h http.Handler, method, path, body string) (status int, answer string) {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func fetchDocument(t *testing.T, routes []Route) any {
	t.Helper()
	rec := httptest.NewRecorder()
	mustHandler(t, routes).ServeHTTP(rec, httptest.NewRequest("GET", "/openapi.json", nil))
	status, text := rec.Code, rec.Body.String()
	if got, _, _ := mime.ParseMediaType(rec.Header().Get("Content-Type")); got != "application/json" {
		t.Errorf("GET /openapi.json: the Content-Type is %q, want application/json", rec.Header().Get("Content-Type"))
	}
	var doc any
	if err := json.Unmarshal([]byte(text), &doc); err != nil || status != http.StatusOK {
		t.Fatalf("GET /openapi.json: status %d, %v\n%s", status, err, text)
	}
	return doc
}

// valueAt returns the value deep inside doc, or nil if a step is missing.
func valueAt(doc any, steps ...string) any {
	for _, step := range steps {
		object, _ := doc.(map[string]any)
		doc = object[step]
	}
	return doc
}

func sortedKeys(object any) []string {
	m, _ := object.(map[string]any)
	return slices.Sorted(maps.Keys(m))
}

// schemaForClients is what a client sees of a schema.
func schemaForClients(t *testing.T, s *jsonschema.Schema) (value any) {
	t.Helper()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

// findEntry returns what the document says about one route.
func findEntry(t *testing.T, doc any, method, path string) any {
	t.Helper()
	entry := valueAt(doc, "paths", path, strings.ToLower(method))
	if entry == nil {
		t.Fatalf("the document says nothing about %s %s", method, path)
	}
	return entry
}

func TestHotelAndServerAgree(t *testing.T) {
	routes := newBoatHire(t)
	entry := findEntry(t, fetchDocument(t, routes), "POST", "/bookings")
	most := valueAt(entry, "requestBody", "content", "application/json", "schema", "properties", "persons", "maximum")
	status, _ := sendRequest(mustHandler(t, routes), "POST", "/bookings", `{"day": "2027-06-19", "boat": "rowing", "persons": 6}`)
	if status != http.StatusBadRequest || most != 4.0 {
		t.Errorf("the document allows %v persons, and the server answers 6 persons with a %d, want 4 and 400", most, status)
	}
}

// sortedByName sorts parameters, because their order means nothing in OpenAPI.
func sortedByName(parameters any) any {
	list, ok := parameters.([]any)
	if !ok {
		return parameters
	}
	return slices.SortedFunc(slices.Values(list), func(a, b any) int {
		return strings.Compare(fmt.Sprint(valueAt(a, "name")), fmt.Sprint(valueAt(b, "name")))
	})
}

func wantAllDescribed(t *testing.T, routes []Route) {
	t.Helper()
	doc := fetchDocument(t, routes)
	want := map[string][]string{}
	for _, r := range routes {
		want[r.Path] = append(want[r.Path], strings.ToLower(r.Method))
	}
	if got := sortedKeys(valueAt(doc, "paths")); !slices.Equal(got, slices.Sorted(maps.Keys(want))) {
		t.Errorf("the document has the paths %q, want %q", got, slices.Sorted(maps.Keys(want)))
	}
	for path, methods := range want {
		slices.Sort(methods)
		if got := sortedKeys(valueAt(doc, "paths", path)); !slices.Equal(got, methods) {
			t.Errorf("the document has the methods %q for %s, want %q", got, path, methods)
		}
	}

	for _, r := range routes {
		name := r.Method + " " + r.Path
		entry := findEntry(t, doc, r.Method, r.Path)
		if got := valueAt(entry, "summary"); got != r.Summary {
			t.Errorf("%s: the summary is %v, want %q", name, got, r.Summary)
		}
		statuses := []string{"200"}
		if diff := cmp.Diff(schemaForClients(t, r.Answer), valueAt(entry, "responses", "200", "content", "application/json", "schema")); diff != "" {
			t.Errorf("%s: the schema of the answer (-want +got):\n%s", name, diff)
		}

		if r.Body != nil {
			statuses = append(statuses, "400")
			if diff := cmp.Diff(schemaForClients(t, r.Body), valueAt(entry, "requestBody", "content", "application/json", "schema")); diff != "" {
				t.Errorf("%s: the schema of the body (-want +got):\n%s", name, diff)
			}
			if valueAt(entry, "requestBody", "required") != true {
				t.Errorf("%s: requestBody.required is not true, and the server answers 400 without a body", name)
			}
		} else if _, there := entry.(map[string]any)["requestBody"]; there {
			t.Errorf("%s takes no body, and the document has a requestBody", name)
		}

		var parameters []any
		for _, part := range strings.Split(r.Path, "/") {
			if strings.HasPrefix(part, "{") {
				parameters = append(parameters, map[string]any{
					"name": strings.Trim(part, "{}"), "in": "path", "required": true, "schema": map[string]any{"type": "string"},
				})
			}
		}
		if parameters != nil {
			statuses = append(statuses, "404")
			if diff := cmp.Diff(sortedByName(any(parameters)), sortedByName(valueAt(entry, "parameters"))); diff != "" {
				t.Errorf("%s: parameters (-want +got):\n%s", name, diff)
			}
		} else if _, there := entry.(map[string]any)["parameters"]; there {
			t.Errorf("%s has no names in its path, and the document has parameters", name)
		}

		if got := sortedKeys(valueAt(entry, "responses")); !slices.Equal(got, statuses) {
			t.Errorf("%s: the document has the responses %q, want %q", name, got, statuses)
		}
		for _, status := range statuses {
			if text, _ := valueAt(entry, "responses", status, "description").(string); text == "" {
				t.Errorf("%s: OpenAPI wants a description for the response %s", name, status)
			}
		}
	}
}

func TestEveryRouteIsDescribed(t *testing.T) {
	wantAllDescribed(t, newBoatHire(t))
}

func TestOtherRoutes(t *testing.T) {
	text := &jsonschema.Schema{Type: "string"}
	handle := func(*http.Request, []byte) (any, bool) { return "", true }
	wantAllDescribed(t, []Route{
		{Method: "GET", Path: "/lakes/{lake}/boats/{boat}", Summary: "One boat", Answer: text, Handle: handle},
		{Method: "PUT", Path: "/lakes/{lake}/boats/{boat}", Summary: "Paint it", Body: text, Answer: text, Handle: handle},
		{Method: "DELETE", Path: "/lakes/{lake}/boats/{boat}", Summary: "Sell it", Answer: text, Handle: handle},
		{Method: "GET", Path: "/weather", Summary: "Wind and rain", Answer: text, Handle: handle},
	})
}

func TestStartOfTheDocument(t *testing.T) {
	want := map[string]any{
		"openapi": "3.1.0",
		"info":    map[string]any{"title": "Boat hire", "version": "1.0.0"},
		"paths":   map[string]any{},
	}
	if diff := cmp.Diff(any(want), fetchDocument(t, nil)); diff != "" {
		t.Errorf("the document without any routes (-want +got):\n%s", diff)
	}
}

func TestRoutesStillWork(t *testing.T) {
	h := mustHandler(t, newBoatHire(t))
	const booking = `{"day":"2027-06-19","boat":"pedal","persons":4}`
	for _, step := range []struct {
		method, path, body string
		status             int
		answer             string // "" if only the status counts
	}{
		{"GET", "/bookings", "", 200, `[]`},
		{"POST", "/bookings", booking, 200, `{"number":1}`},
		{"POST", "/bookings", `{"day":"2027-06-19","boat":"sailing","persons":4}`, 400, ""},
		{"POST", "/bookings", "", 400, ""},
		{"GET", "/bookings", "", 200, `[` + booking + `]`},
		{"GET", "/bookings/1", "", 200, booking},
		{"GET", "/bookings/2", "", 404, ""},
		{"POST", "/bell", "", 200, `"coming"`},
	} {
		status, answer := sendRequest(h, step.method, step.path, step.body)
		if status != step.status || step.answer != "" && answer != step.answer {
			t.Errorf("%s %s %s: %d %s, want %d %s", step.method, step.path, step.body, status, answer, step.status, step.answer)
		}
	}
}
