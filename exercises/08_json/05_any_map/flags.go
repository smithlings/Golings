// I AM NOT DONE

// When you do not know the shape of the JSON, decode into map[string]any.
// Each value comes back as one of: string, float64, bool, nil, []any or
// map[string]any. Every JSON number becomes a float64, even 3, because
// JSON itself does not tell integers apart from decimals.
//
//	var doc map[string]any
//	json.Unmarshal(data, &doc)
//
// Run the exercise and read the error. It names the type it got.
//
// When you do know the shape, a struct is clearer and checks the types for
// you. Use the map only for data you cannot describe up front.
//
// Done when: RetryLimit returns a numeric "retries" value as an int, and an
// error when "retries" is missing, is not a number, or the input is not
// JSON.
package flags

import (
	"encoding/json"
	"fmt"
)

func RetryLimit(data []byte) (int, error) {
	var cfg map[string]any
	if err := json.Unmarshal(data, &cfg); err != nil {
		return 0, err
	}
	n, ok := cfg["retries"].(int)
	if !ok {
		return 0, fmt.Errorf("retries: want a number, got %T", cfg["retries"])
	}
	return n, nil
}
