// Wrong: 9007199254740993 becomes 9007199254740992.

package flags

import (
	"encoding/json"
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
	var cfg map[string]any
	if err := json.Unmarshal(data, &cfg); err != nil {
		return 0, err
	}
	n, ok := cfg[key].(float64)
	if !ok {
		return 0, fmt.Errorf("%s: want a number, got %T", key, cfg[key])
	}
	if n != float64(int64(n)) {
		return 0, fmt.Errorf("%s: want a whole number, got %v", key, n)
	}
	return int64(n), nil
}
