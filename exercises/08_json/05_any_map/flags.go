// I AM NOT DONE

// When you do not know the shape of the JSON, decode into map[string]any.
// Each value comes back as one of: string, float64, bool, nil, []any or
// map[string]any. Every JSON number becomes a float64, even 3, because
// JSON itself does not tell integers apart from decimals.
//
//	var doc map[string]any
//	json.Unmarshal(data, &doc)
//	ratio, ok := doc["ratio"].(float64)
//
// When you do know the shape, a struct is clearer and checks the types for
// you. Use the map only for data you cannot describe up front.
//
// TODO:
//  1. Run the exercise and read the error. It names the type it got.
//  2. Fix RetryLimit so a numeric "retries" value is accepted and returned
//     as an int. Keep the error for values that are not numbers.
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
