// Wrong: More is false in front of a closing bracket, so {"retries": 3}} is accepted.

package flags

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

func RetryLimit(data []byte) (int, error) {
	n, err := number(data, "retries")
	return int(n), err
}

// AccountID returns the account that the flags belong to.
func AccountID(data []byte) (int64, error) {
	return number(data, "account_id")
}

// number returns the whole number that data has under key.
func number(data []byte, key string) (int64, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber() // keep the digits as they were written
	var cfg map[string]any
	if err := dec.Decode(&cfg); err != nil {
		return 0, err
	}
	if dec.More() {
		return 0, errors.New("flags: something follows the JSON")
	}
	n, ok := cfg[key].(json.Number)
	if !ok {
		return 0, fmt.Errorf("%s: want a number, got %T", key, cfg[key])
	}
	whole, err := n.Int64()
	if err != nil {
		return 0, fmt.Errorf("%s: want a whole number: %w", key, err)
	}
	return whole, nil
}
