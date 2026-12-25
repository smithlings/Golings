// Sound: reads one more token after the object, and io.EOF says that nothing follows.

package flags

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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
	var cfg map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&cfg); err != nil {
		return 0, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return 0, fmt.Errorf("more after the object")
	}
	n, ok := cfg[key].(json.Number)
	if !ok {
		return 0, fmt.Errorf("%s: want a number, got %T", key, cfg[key])
	}
	return n.Int64()
}
