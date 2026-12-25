// I AM NOT DONE

// OpenAPI is a format for a JSON document that describes a whole HTTP API: each path, each
// method, what goes in and what comes out. From version 3.1 on, the bodies and answers in it
// are JSON Schema, as in the last exercise. Programs read it to show pages for people, to write
// clients and to try requests.
//
// A boat hire serves such a document at /openapi.json. Somebody typed it in, once. The hotel
// by the lake wrote its program by it, and gets a 400 for 6 persons, which the document allows.
// The rules that the server really uses are in routes.go, in a list of Routes. A path in
// OpenAPI looks like a path in http.ServeMux, and json.Marshal prints a *jsonschema.Schema.
//
// Ask yourself: Which parts of the document does the list know already?
//
// Done when: for any list of Route values, from BoatHire or elsewhere, Handler serves a
// document at /openapi.json that describes exactly these routes, in the form of the one below,
// with the Content-Type application/json.
//
//   - openapi and info are the same. paths has each path once, and in it an entry for each of
//     its methods, in small letters. Without any routes, paths is {}.
//   - An entry has the summary, and the schema of the Answer under responses.
//   - Only a route with a Body has a requestBody and the response 400.
//   - Only a route with names in its path has parameters, one for each name, and the response
//     404.
//
// The routes work already, and routes.go stays as it is. The types Booking and Ticket are
// there, too.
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
									"persons": { "type": "integer", "minimum": 1, "maximum": 6 }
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
