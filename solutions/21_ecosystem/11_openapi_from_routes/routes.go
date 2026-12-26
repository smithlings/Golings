package openapifromroutes

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
)

// Route is one thing that a client can ask for.
type Route struct {
	Method string // in capitals, such as "GET"

	// Path is what http.ServeMux gets, such as "/bookings/{number}". There can be several names
	// in braces, and each fills the whole space between two slashes. The forms {name...} and
	// {$} are not used here.
	Path string

	Summary string
	Body    *jsonschema.Schema // nil if the route takes no body
	Answer  *jsonschema.Schema

	// Handle gets a body that has passed the check, or nil if the route takes none. It
	// returns false if the thing named in the path does not exist.
	Handle func(r *http.Request, body []byte) (answer any, found bool)
}

// Booking is a boat for some people on one day.
type Booking struct {
	Day     string `json:"day" jsonschema:"such as 2027-06-19"`
	Boat    string `json:"boat"`
	Persons int    `json:"persons"`
	Name    string `json:"name,omitempty"`
}

// Ticket is what somebody gets for a Booking.
type Ticket struct {
	Number int `json:"number"`
}

// BoatHire returns the routes of a new boat hire, without any bookings.
func BoatHire() ([]Route, error) {
	booking, err := jsonschema.For[Booking](nil)
	if err != nil {
		return nil, err
	}
	booking.Properties["day"].Pattern = `^[0-9]{4}-[0-9]{2}-[0-9]{2}$`
	booking.Properties["boat"].Enum = []any{"rowing", "pedal"}
	booking.Properties["persons"].Minimum = new(1.0)
	booking.Properties["persons"].Maximum = new(4.0)
	ticket, err := jsonschema.For[Ticket](nil)
	if err != nil {
		return nil, err
	}

	var mu sync.Mutex
	bookings := []Booking{}
	return []Route{
		{
			Method: "POST", Path: "/bookings", Summary: "Book a boat",
			Body: booking, Answer: ticket,
			Handle: func(_ *http.Request, body []byte) (any, bool) {
				var b Booking
				if err := json.Unmarshal(body, &b); err != nil {
					return nil, false
				}
				mu.Lock()
				defer mu.Unlock()
				bookings = append(bookings, b)
				return Ticket{len(bookings)}, true
			},
		},
		{
			Method: "GET", Path: "/bookings", Summary: "All bookings, the first one first",
			Answer: &jsonschema.Schema{Type: "array", Items: booking},
			Handle: func(*http.Request, []byte) (any, bool) {
				mu.Lock()
				defer mu.Unlock()
				return slices.Clone(bookings), true
			},
		},
		{
			Method: "GET", Path: "/bookings/{number}", Summary: "One booking",
			Answer: booking,
			Handle: func(r *http.Request, _ []byte) (any, bool) {
				n, err := strconv.Atoi(r.PathValue("number"))
				mu.Lock()
				defer mu.Unlock()
				if err != nil || n < 1 || n > len(bookings) {
					return nil, false
				}
				return bookings[n-1], true
			},
		},
		{
			Method: "POST", Path: "/bell", Summary: "Call somebody to the landing stage",
			Answer: &jsonschema.Schema{Type: "string"},
			Handle: func(*http.Request, []byte) (any, bool) { return "coming", true },
		},
	}, nil
}
