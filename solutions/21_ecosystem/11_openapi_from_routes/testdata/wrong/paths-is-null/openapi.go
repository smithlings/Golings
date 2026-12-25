// Wrong: starts with a nil map, which is printed as null when there are no routes.

package openapifromroutes

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

type document struct {
	OpenAPI string                          `json:"openapi"`
	Info    info                            `json:"info"`
	Paths   map[string]map[string]operation `json:"paths"` // by path, then by method
}

type info struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type operation struct {
	Summary     string              `json:"summary"`
	Parameters  []parameter         `json:"parameters,omitempty"`
	RequestBody *requestBody        `json:"requestBody,omitempty"`
	Responses   map[string]response `json:"responses"` // by status
}

type parameter struct {
	Name     string             `json:"name"`
	In       string             `json:"in"`
	Required bool               `json:"required"`
	Schema   *jsonschema.Schema `json:"schema"`
}

type requestBody struct {
	Required bool    `json:"required"`
	Content  content `json:"content"`
}

type response struct {
	Description string  `json:"description"`
	Content     content `json:"content,omitempty"`
}

type content map[string]media // by media type

type media struct {
	Schema *jsonschema.Schema `json:"schema"`
}

// describe makes the document for routes.
func describe(routes []Route) document {
	var paths map[string]map[string]operation
	for _, route := range routes {
		if paths == nil {
			paths = map[string]map[string]operation{}
		}
		if paths[route.Path] == nil {
			paths[route.Path] = map[string]operation{}
		}
		paths[route.Path][strings.ToLower(route.Method)] = describeRoute(route)
	}
	return document{OpenAPI: "3.1.0", Info: info{Title: "Boat hire", Version: "1.0.0"}, Paths: paths}
}

func describeRoute(route Route) operation {
	op := operation{
		Summary:   route.Summary,
		Responses: map[string]response{"200": {Description: "Done", Content: content{"application/json": {route.Answer}}}},
	}
	if route.Body != nil {
		op.RequestBody = &requestBody{Required: true, Content: content{"application/json": {route.Body}}}
		op.Responses["400"] = response{Description: "The body breaks a rule"}
	}
	for part := range strings.SplitSeq(route.Path, "/") {
		if name, ok := strings.CutPrefix(part, "{"); ok {
			op.Parameters = append(op.Parameters, parameter{
				Name: strings.TrimSuffix(name, "}"), In: "path", Required: true, Schema: &jsonschema.Schema{Type: "string"},
			})
			op.Responses["404"] = response{Description: "There is no such thing"}
		}
	}
	return op
}

// Handler serves the routes, and at /openapi.json their description.
func Handler(routes []Route) (http.Handler, error) {
	mux := http.NewServeMux()
	for _, route := range routes {
		check := func([]byte) error { return nil }
		if route.Body != nil {
			checker, err := route.Body.Resolve(nil)
			if err != nil {
				return nil, err
			}
			check = func(body []byte) error {
				var value any
				if err := json.Unmarshal(body, &value); err != nil {
					return err
				}
				return checker.Validate(value)
			}
		}
		mux.HandleFunc(route.Method+" "+route.Path, func(w http.ResponseWriter, r *http.Request) {
			var body []byte
			if route.Body != nil {
				var err error
				if body, err = io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20)); err == nil {
					err = check(body)
				}
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
			}
			answer, found := route.Handle(r, body)
			if !found {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			// A client that has gone away does not need the rest.
			_ = json.NewEncoder(w).Encode(answer)
		})
	}
	printed, err := json.Marshal(describe(routes))
	if err != nil {
		return nil, err
	}
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(printed)
	})
	return mux, nil
}
