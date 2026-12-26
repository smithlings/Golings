package forecast

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// forecastFrom runs GetForecast against a server that answers with body.
func forecastFrom(t *testing.T, body string) (Forecast, error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, body)
	}))
	defer srv.Close()
	return GetForecast(srv.Client(), srv.URL)
}

func TestGetForecast(t *testing.T) {
	got, err := forecastFrom(t, `{"city":"Lisbon","temp_c":21.5,"conditions":["sunny","breezy"]}`)
	if err != nil {
		t.Fatalf("GetForecast: %v", err)
	}
	if got.City != "Lisbon" || got.TempC != 21.5 || !slices.Equal(got.Conditions, []string{"sunny", "breezy"}) {
		t.Errorf("GetForecast = %+v, want Lisbon, 21.5, [sunny breezy]", got)
	}
}

func TestZeroDegrees(t *testing.T) {
	got, err := forecastFrom(t, `{"city":"Oslo","temp_c":0,"conditions":["snow"]}`)
	if err != nil || got.City != "Oslo" || got.TempC != 0 {
		t.Errorf("GetForecast = %+v, %v for a station that measured 0 degrees, want Oslo with 0 and no error", got, err)
	}
}

func TestNoReading(t *testing.T) {
	for _, body := range []string{`{"city":"Oslo","conditions":["dark"]}`, `{"city":"Oslo","temp_c":null}`} {
		got, err := forecastFrom(t, body)
		if !errors.Is(err, ErrNoReading) {
			t.Errorf("GetForecast = %+v, %v for the answer %s, want an error that wraps ErrNoReading: nobody measured 0 degrees", got, err, body)
		}
	}
}

func TestBodyCutOff(t *testing.T) {
	_, err := forecastFrom(t, `{"city":"Lisbon","temp_c":21.5,"condi`)
	if !errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, ErrNoReading) {
		t.Errorf("GetForecast error = %v for half an answer, want one that wraps %q, so that the caller can try again", err, io.ErrUnexpectedEOF)
	}
}
