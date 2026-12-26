// Wrong: a real frost of 0 degrees is reported as no reading.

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
	var f Forecast
	if err := json.NewDecoder(resp.Body).Decode(&f); err != nil {
		return Forecast{}, fmt.Errorf("decode forecast: %w", err)
	}
	if f.TempC == 0 {
		return Forecast{}, ErrNoReading
	}
	return f, nil
}
