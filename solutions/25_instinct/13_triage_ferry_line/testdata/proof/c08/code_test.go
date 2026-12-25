package c08

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestTheReaderDecides(t *testing.T) {
	s := &Server{today: func() []Departure { return []Departure{{"Tern", "08:15", 25}} }}
	w := httptest.NewRecorder()
	s.departures(w, httptest.NewRequest("GET", "/departures", nil))

	var website []struct {
		MinutesLate int `json:"minutes_late"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &website); err != nil || website[0].MinutesLate != 25 {
		t.Errorf("the website reads %+v, %v", website, err)
	}
	var oldApp []struct {
		Delay int `json:"delay"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &oldApp); err != nil || len(oldApp) != 1 || oldApp[0].Delay != 0 {
		t.Errorf("an old app reads %+v, %v, want no delay and no error", oldApp, err)
	}
}
