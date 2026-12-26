package flags

import "testing"

func TestRetryLimit(t *testing.T) {
	n, err := RetryLimit([]byte(`{"retries": 3, "backoff": "2s", "regions": ["eu", "us"]}`))
	if err != nil || n != 3 {
		t.Errorf("RetryLimit = %d, %v; want 3, nil", n, err)
	}
	if n, err := RetryLimit([]byte("{\"retries\": 4}\n")); err != nil || n != 4 {
		t.Errorf("RetryLimit with a line break at the end = %d, %v; want 4, nil", n, err)
	}
	for _, bad := range []string{
		`{"retries": "three"}`,
		`{"retries": 3.7}`,
		`{"retries": null}`,
		`{"retries": 1e30}`,
		`{"backoff": "2s"}`,
		`not json`,
		`{"retries": 3} {"retries": 5}`,
		`{"retries": 3} # was 5`,
		`{"retries": 3}}`,
	} {
		if n, err := RetryLimit([]byte(bad)); err == nil {
			t.Errorf("RetryLimit(%s) = %d and no error, want an error", bad, n)
		}
	}
}

func TestAccountID(t *testing.T) {
	for _, tt := range []struct {
		data string
		want int64
	}{
		{`{"account_id": 81}`, 81},
		{`{"account_id": 9007199254740993, "retries": 3}`, 9007199254740993},
		{`{"account_id": 9223372036854775807}`, 9223372036854775807},
		{`{"account_id": -9007199254740993}`, -9007199254740993},
		{`{"account_id": -9223372036854775808}`, -9223372036854775808},
	} {
		if id, err := AccountID([]byte(tt.data)); err != nil || id != tt.want {
			t.Errorf("AccountID(%s) = %d, %v; want %d, nil: an ID that is off by one is someone else's account", tt.data, id, err, tt.want)
		}
	}
	for _, bad := range []string{
		`{"account_id": "81"}`,
		`{"account_id": 81.5}`,
		`{"account_id": null}`,
		`{"account_id": 9223372036854775808}`,
		`{"account_id": 81`,
		`{"account_id": 81} {"account_id": 82}`,
		`{"account_id": 81} # was 82`,
		`{"account_id": 81}]`,
		`{"retries": 3}`,
	} {
		if id, err := AccountID([]byte(bad)); err == nil {
			t.Errorf("AccountID(%s) = %d and no error, want an error", bad, id)
		}
	}
}
