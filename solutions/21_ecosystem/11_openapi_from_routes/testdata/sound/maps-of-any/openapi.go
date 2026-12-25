// Sound: builds the document from maps, without a type for each part.

package openapifromroutes

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

type object = map[string]any

func content(s *jsonschema.Schema) object {
	return object{"application/json": object{"schema": s}}
}

// describe makes the document for routes.
func describe(routes []Route) object {
	paths := object{}
	for _, route := range routes {
		responses := object{"200": object{"description": "Done", "content": content(route.Answer)}}
		entry := object{"summary": route.Summary, "responses": responses}
		if route.Body != nil {
			entry["requestBody"] = object{"required": true, "content": content(route.Body)}
			responses["400"] = object{"description": "The body breaks a rule"}
		}
		var parameters []object
		for _, match := range names.FindAllStringSubmatch(route.Path, -1) {
			parameters = append(parameters, object{"name": match[1], "in": "path", "required": true, "schema": object{"type": "string"}})
		}
		if parameters != nil {
			entry["parameters"] = parameters
			responses["404"] = object{"description": "There is no such thing"}
		}
		methods, ok := paths[route.Path].(object)
		if !ok {
			methods = object{}
			paths[route.Path] = methods
		}
		methods[strings.ToLower(route.Method)] = entry
	}
	return object{"openapi": "3.1.0", "info": object{"title": "Boat hire", "version": "1.0.0"}, "paths": paths}
}

var names = regexp.MustCompile(`\{([^}]+)\}`)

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
