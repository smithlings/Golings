package duration

import (
	"encoding/json"
	"testing"
	"time"
)

type Job struct {
	Name  string   `json:"name"`
	Every Duration `json:"every"`
}

func TestDecode(t *testing.T) {
	var j Job
	if err := json.Unmarshal([]byte(`{"name":"backup","every":"1h30m"}`), &j); err != nil {
		t.Fatalf("Unmarshal returned %v: does *Duration have an UnmarshalJSON method?", err)
	}
	if time.Duration(j.Every) != 90*time.Minute {
		t.Errorf("Every = %v, want 1h30m0s", time.Duration(j.Every))
	}
}

func TestRoundTrip(t *testing.T) {
	out, err := json.Marshal(Job{Name: "backup", Every: Duration(90 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	var j Job
	if err := json.Unmarshal(out, &j); err != nil || time.Duration(j.Every) != 90*time.Minute {
		t.Errorf("round trip of %s gave %v, %v", out, time.Duration(j.Every), err)
	}
}

func TestRejectsNonsense(t *testing.T) {
	var j Job
	if err := json.Unmarshal([]byte(`{"name":"backup","every":"soon"}`), &j); err == nil {
		t.Errorf(`"soon" decoded without an error`)
	}
}
