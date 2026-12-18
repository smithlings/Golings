// I AM NOT DONE

// To read a JSON response, decode straight from the body with
// json.NewDecoder. You do not need to read it into a []byte first.
//
// Decode, like json.Unmarshal, fills in a value through the argument you
// hand it, so what it is handed must be somewhere it can write.
//
//	dec := json.NewDecoder(r)
//	err := dec.Decode(dst)
//
// Ask yourself: What does Decode write into, given what GetForecast passes?
//
// Done when: GetForecast returns the decoded Forecast (city, temperature and
// conditions) and no error.
package forecast

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Forecast is the weather service's answer.
type Forecast struct {
	City       string   `json:"city"`
	TempC      float64  `json:"temp_c"`
	Conditions []string `json:"conditions"`
}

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
	var f *Forecast
	if err := json.NewDecoder(resp.Body).Decode(f); err != nil {
		return Forecast{}, fmt.Errorf("decode forecast: %w", err)
	}
	return *f, nil
}
