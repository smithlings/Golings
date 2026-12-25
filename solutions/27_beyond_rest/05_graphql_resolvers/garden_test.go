package resolvers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// garden counts how often its sensor is read. The sensor of plot 2 is broken.
func garden(reads *int) *Garden {
	return &Garden{
		Plots: []Plot{
			{Number: 1, Gardener: "Ada", Crops: []Crop{{"beans", true}, {"kale", false}, {"peas", true}}},
			{Number: 2},
		},
		Sensor: func(_ context.Context, number int32) (float64, error) {
			*reads++
			if number == 2 {
				return 0, errors.New("no signal")
			}
			return 0.35, nil
		},
	}
}

// ask sends a query as a browser would: a POST with JSON. It returns the data and the
// texts of the errors.
func ask(t *testing.T, g *Garden, query string) (data any, errs []string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	Handler(g).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(string(body))))
	var answer struct {
		Data   any
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil {
		t.Fatalf("%s: the answer is no JSON: %v", query, err)
	}
	for _, e := range answer.Errors {
		errs = append(errs, e.Message)
	}
	return answer.Data, errs
}

// parse turns the JSON of a table row into what ask returns.
func parse(t *testing.T, text string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestFields(t *testing.T) {
	for _, tt := range []struct{ query, want string }{
		{`{ plot(number: 1) { number } }`, `{"plot": {"number": 1}}`},
		{`{ plot(number: 9) { number gardener } }`, `{"plot": null}`},
		{`{ plot(number: 1) { gardener } }`, `{"plot": {"gardener": "Ada"}}`},
		{`{ plot(number: 2) { number gardener } }`, `{"plot": {"number": 2, "gardener": null}}`},
		{`{ plot(number: 1) { moisture } }`, `{"plot": {"moisture": 0.35}}`},
		{`{ plot(number: 1) { crops { name ripe } } }`,
			`{"plot": {"crops": [{"name": "beans", "ripe": true}, {"name": "kale", "ripe": false}, {"name": "peas", "ripe": true}]}}`},
		{`{ plot(number: 1) { crops(ripe: true) { name } } }`, `{"plot": {"crops": [{"name": "beans"}, {"name": "peas"}]}}`},
		{`{ plot(number: 1) { crops(ripe: false) { name } } }`, `{"plot": {"crops": [{"name": "kale"}]}}`},
		{`{ plot(number: 2) { crops { name } } }`, `{"plot": {"crops": []}}`},
	} {
		reads := 0
		got, errs := ask(t, garden(&reads), tt.query)
		if len(errs) > 0 {
			t.Errorf("%s\n\tfailed with %q", tt.query, errs)
		} else if !reflect.DeepEqual(got, parse(t, tt.want)) {
			text, _ := json.Marshal(got)
			t.Errorf("%s\n\tgot  %s\n\twant %s", tt.query, text, tt.want)
		}
	}
}

func TestBrokenSensor(t *testing.T) {
	reads := 0
	got, errs := ask(t, garden(&reads), `{ plot(number: 2) { number moisture } }`)
	if want := parse(t, `{"plot": {"number": 2, "moisture": null}}`); !reflect.DeepEqual(got, want) {
		text, _ := json.Marshal(got)
		t.Errorf("the sensor is broken: the data is %s, want number 2 and null for moisture. Errors: %q", text, errs)
	}
	if len(errs) != 1 || !strings.Contains(errs[0], "no signal") {
		t.Errorf("the sensor is broken: the errors are %q, want one that says no signal", errs)
	}
}

func TestSensorGetsTheContext(t *testing.T) {
	type key struct{}
	var got any
	g := &Garden{Plots: []Plot{{Number: 1}}, Sensor: func(ctx context.Context, _ int32) (float64, error) {
		got = ctx.Value(key{})
		return 0.35, nil
	}}
	req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(`{"query": "{ plot(number: 1) { moisture } }"}`))
	Handler(g).ServeHTTP(httptest.NewRecorder(), req.WithContext(context.WithValue(t.Context(), key{}, "ada")))
	if got != "ada" {
		t.Error("the sensor got another ctx than the one of the request, so it goes on when the client has left")
	}
}

func TestSensorOnlyWhenAsked(t *testing.T) {
	reads := 0
	ask(t, garden(&reads), `{ plot(number: 1) { number gardener crops { name } } }`)
	if reads != 0 {
		t.Errorf("a query without moisture read the sensor %d times, want 0", reads)
	}
	ask(t, garden(&reads), `{ plot(number: 1) { moisture } }`)
	if reads != 1 {
		t.Errorf("a query with moisture read the sensor %d times, want 1", reads)
	}
}

// TestSchema asks the server for its schema, as tools for GraphQL do.
func TestSchema(t *testing.T) {
	reads := 0
	for _, tt := range []struct{ typ, want string }{
		{"Plot", `{"number": "NON_NULL", "gardener": "SCALAR", "moisture": "SCALAR", "crops": "NON_NULL"}`},
		{"Crop", `{"name": "NON_NULL", "ripe": "NON_NULL"}`},
	} {
		data, errs := ask(t, garden(&reads), `{ __type(name: "`+tt.typ+`") { fields { name type { kind } } } }`)
		typ, _ := data.(map[string]any)["__type"].(map[string]any)
		if typ == nil {
			t.Errorf("the schema has no type %s. Errors: %q", tt.typ, errs)
			continue
		}
		got := map[string]any{}
		for _, f := range typ["fields"].([]any) {
			f := f.(map[string]any)
			got[f["name"].(string)] = f["type"].(map[string]any)["kind"]
		}
		if want := parse(t, tt.want); !reflect.DeepEqual(got, want) {
			t.Errorf("the fields of %s are %v, want %v (NON_NULL stands for a type with a !)", tt.typ, got, want)
		}
	}
}
