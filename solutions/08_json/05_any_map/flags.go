// When you do not know the shape of the JSON, decode into map[string]any. The keys
// are strings, and an any can hold a value of every type. Each value has the Go type
// that encoding/json chose for it, and your code has to ask for that type:
//
//	var doc map[string]any
//	err := json.Unmarshal(data, &doc)
//	title, ok := doc["title"].(string)
//
// This service reads two numbers from flags that another team writes: how often to
// retry, and which account the flags belong to. Account numbers get large.
//
// A json.Decoder does the same work as json.Unmarshal, and has a few settings. One of
// them, UseNumber, changes what a number becomes in the map. The decoder reads from an
// io.Reader, and bytes.NewReader makes one from a []byte:
//
//	dec := json.NewDecoder(bytes.NewReader(data))
//	dec.UseNumber()
//	err := dec.Decode(&doc)
//
// With UseNumber, a number arrives as a json.Number. Its Int64 method returns an int64 and
// an error. Decode reads one value and ignores what follows. json.Valid(data) checks all of it.
//
// When you do know the shape, a struct is clearer and checks the types for
// you. Use the map only for data you cannot describe up front.
//
// Done when:
//
//   - RetryLimit returns "retries" as an int.
//   - AccountID returns "account_id" exactly, for every number that fits into
//     an int64, a negative one too.
//   - Both return an error when their value is missing, null or not a number,
//     when it has a fraction such as 3.7, and when it is too large. Numbers
//     written as 3.0 or 1e2 may be rejected.
//   - Both return an error when the input is not JSON, or when something
//     follows the JSON object. A line break at the end is fine.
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

// number returns the whole number that data has under key. In its error, %T prints the
// type of a value, such as string.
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
	whole, err := n.Int64()
	if err != nil {
		return 0, fmt.Errorf("%s: want a whole number: %w", key, err)
	}
	return whole, nil
}
