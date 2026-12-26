package settings

// The tests for the change in compare/change.md. golings verify compare runs
// them against compare/a_changed and compare/b_changed. They live under
// testdata so that go test ./... does not build them on their own.

import (
	"strings"
	"testing"
)

func TestLoadFive(t *testing.T) {
	got, err := Load(map[string]string{"RETRIES": "5", "TIMEOUT_SECS": "600", "WORKERS": "2"})
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Workers: 2, QueueDepth: 100, Retries: 5, Batch: 50, TimeoutSecs: 600}
	if got != want {
		t.Errorf("Load = %+v, want %+v", got, want)
	}
	got, err = Load(map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	want = Config{Workers: 4, QueueDepth: 100, Retries: 3, Batch: 50, TimeoutSecs: 30}
	if got != want {
		t.Errorf("Load of nothing = %+v, want %+v", got, want)
	}
}

func TestLoadReportsEveryBadValue(t *testing.T) {
	_, err := Load(map[string]string{
		"WORKERS":      "many",
		"QUEUE_DEPTH":  "100",
		"RETRIES":      "11",
		"BATCH":        "0",
		"TIMEOUT_SECS": "601",
	})
	if err == nil {
		t.Fatal("Load accepted four bad values")
	}
	msg := err.Error()
	for _, want := range []string{`WORKERS="many"`, `RETRIES="11"`, `BATCH="0"`, `TIMEOUT_SECS="601"`} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q does not mention %s", msg, want)
		}
	}
	if strings.Contains(msg, "QUEUE_DEPTH") {
		t.Errorf("error %q blames QUEUE_DEPTH, which is fine", msg)
	}
}

func TestDescribe(t *testing.T) {
	want := "WORKERS default 4 max 64\n" +
		"QUEUE_DEPTH default 100 max 10000\n" +
		"RETRIES default 3 max 10\n" +
		"BATCH default 50 max 1000\n" +
		"TIMEOUT_SECS default 30 max 600\n"
	if got := Describe(); got != want {
		t.Errorf("Describe() = %q, want %q", got, want)
	}
}
