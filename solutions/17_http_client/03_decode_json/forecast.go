// To read a JSON response, decode straight from the body with
// json.NewDecoder. You do not need to read it into a []byte first.
//
// Decode, like json.Unmarshal, fills in a value through the argument you
// hand it, so what it is handed must be somewhere it can write.
//
//	dec := json.NewDecoder(r)
//	err := dec.Decode(dst)
//
// Decode does not complain about a field that is missing. The field in your
// struct keeps the value it had. At night, when its sensor sleeps, a station
// sends its city without a temperature, and a farmer who reads 0 degrees will
// cover the plants.
//
// Ask yourself: What does Decode write into, given what GetForecast passes? And
// which Go type can say "there was no number"?
//
// Done when:
//
//   - GetForecast returns the decoded Forecast (city, temperature and
//     conditions) and no error. A temperature of 0 is a normal one.
//   - When temp_c is missing or null, it returns an error that wraps
//     ErrNoReading.
//   - When the body is cut off in the middle, it returns an error that wraps
//     io.ErrUnexpectedEOF, and not ErrNoReading.
//   - Forecast keeps its fields and their types. Other code uses them.
package forecast

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Forecast is the weather service's answer.
type Forecast struct {
	City       string   `json:"city"`
	TempC      float64  `json:"temp_c"`
	Conditions []string `json:"conditions"`
}

// ErrNoReading means that the station answered without a temperature.
var ErrNoReading = errors.New("no temperature reading")

// GetForecast fetches and decodes the forecast at url.
func GetForecast(client *http.Client, url string) (Forecast, error) {
	resp, err := client.Get(url)
	if err != nil {
		return Forecast{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Forecast{}, fmt.Errorf("get %s: %s", url, resp.Status)
	}
	var body struct {
		City       string   `json:"city"`
		TempC      *float64 `json:"temp_c"` // nil when there is none
		Conditions []string `json:"conditions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Forecast{}, fmt.Errorf("decode forecast: %w", err)
	}
	if body.TempC == nil {
		return Forecast{}, fmt.Errorf("forecast for %q: %w", body.City, ErrNoReading)
	}
	return Forecast{City: body.City, TempC: *body.TempC, Conditions: body.Conditions}, nil
}
