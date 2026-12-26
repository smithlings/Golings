// Wrong: the caller cannot see that the answer was cut off.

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
		return Forecast{}, fmt.Errorf("decode forecast: %v", err)
	}
	if body.TempC == nil {
		return Forecast{}, fmt.Errorf("forecast for %q: %w", body.City, ErrNoReading)
	}
	return Forecast{City: body.City, TempC: *body.TempC, Conditions: body.Conditions}, nil
}
