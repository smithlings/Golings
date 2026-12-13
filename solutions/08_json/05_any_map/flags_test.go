package flags

import "testing"

func TestRetryLimit(t *testing.T) {
	n, err := RetryLimit([]byte(`{"retries": 3, "backoff": "2s", "regions": ["eu", "us"]}`))
	if err != nil || n != 3 {
		t.Errorf("RetryLimit = %d, %v; want 3, nil", n, err)
	}
	for _, bad := range []string{`{"retries": "three"}`, `{"backoff": "2s"}`, `not json`} {
		if _, err := RetryLimit([]byte(bad)); err == nil {
			t.Errorf("RetryLimit(%s) returned no error", bad)
		}
	}
}
