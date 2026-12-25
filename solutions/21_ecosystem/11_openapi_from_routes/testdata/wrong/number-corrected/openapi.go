// Wrong: corrects the number in the typed document, which stays a second copy.

package openapifromroutes

import (
	"encoding/json"
	"io"
	"net/http"
)

// document is what /openapi.json returns.
const document = `{
	"openapi": "3.1.0",
	"info": { "title": "Boat hire", "version": "1.0.0" },
	"paths": {
		"/bookings": {
			"post": {
				"summary": "Book a boat",
				"requestBody": {
					"required": true,
					"content": {
						"application/json": {
							"schema": {
								"type": "object",
								"required": ["day", "boat", "persons"],
								"properties": {
									"day": { "type": "string" },
									"boat": { "enum": ["rowing", "pedal"] },
									"persons": { "type": "integer", "minimum": 1, "maximum": 4 }
								}
							}
						}
					}
				},
				"responses": {
					"200": {
						"description": "Done",
						"content": {
							"application/json": {
								"schema": { "type": "object", "properties": { "number": { "type": "integer" } } }
							}
						}
					},
					"400": { "description": "The body breaks a rule" }
				}
			}
		},
		"/bookings/{number}": {
			"get": {
				"summary": "One booking",
				"parameters": [
					{ "name": "number", "in": "path", "required": true, "schema": { "type": "string" } }
				],
				"responses": {
					"200": {
						"description": "Done",
						"content": { "application/json": { "schema": { "type": "object" } } }
					},
					"404": { "description": "There is no such thing" }
				}
			}
		}
	}
}`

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
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, document)
	})
	return mux, nil
}
