package forecast

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestGetForecast(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"city":"Lisbon","temp_c":21.5,"conditions":["sunny","breezy"]}`))
	}))
	defer srv.Close()

	got, err := GetForecast(srv.Client(), srv.URL)
	if err != nil {
		t.Fatalf("GetForecast: %v", err)
	}
	if got.City != "Lisbon" || got.TempC != 21.5 || !slices.Equal(got.Conditions, []string{"sunny", "breezy"}) {
		t.Errorf("GetForecast = %+v, want Lisbon, 21.5, [sunny breezy]", got)
	}
}
