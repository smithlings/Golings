// Wrong: an int64 can be negative, and this account number is not read.

package flags

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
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
	// A Decoder stops after the first value, so check all of data first.
	if !json.Valid(data) {
		return 0, errors.New("flags are not valid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber() // keep the digits as they were written
	var cfg map[string]any
	if err := dec.Decode(&cfg); err != nil {
		return 0, err
	}
	n, ok := cfg[key].(json.Number)
	if !ok {
		return 0, fmt.Errorf("%s: want a number, got %T", key, cfg[key])
	}
	whole, err := strconv.ParseUint(n.String(), 10, 63)
	if err != nil {
		return 0, fmt.Errorf("%s: want a whole number: %w", key, err)
	}
	return int64(whole), nil
}
