package batchpayloads

import (
	"encoding/json"
	"testing"
)

func TestBuild(t *testing.T) {
	cases := []struct {
		name       string
		shared     []Entry
		recipients []string
		own        map[string]Entry
		want       []string
	}{
		{
			name:       "spare capacity",
			shared:     append(make([]Entry, 0, 8), Entry{"ana", "login"}, Entry{"ana", "export"}),
			recipients: []string{"audit@example.com", "legal@example.com", "ops@example.com"},
			own: map[string]Entry{
				"audit@example.com": {"sys", "seal"},
				"legal@example.com": {"sys", "hold"},
				"ops@example.com":   {"sys", "archive"},
			},
			want: []string{
				`{"to":"audit@example.com","entries":[{"actor":"ana","action":"login"},{"actor":"ana","action":"export"},{"actor":"sys","action":"seal"}]}`,
				`{"to":"legal@example.com","entries":[{"actor":"ana","action":"login"},{"actor":"ana","action":"export"},{"actor":"sys","action":"hold"}]}`,
				`{"to":"ops@example.com","entries":[{"actor":"ana","action":"login"},{"actor":"ana","action":"export"},{"actor":"sys","action":"archive"}]}`,
			},
		},
		{
			name:       "exact capacity",
			shared:     []Entry{{"bo", "delete"}},
			recipients: []string{"a.invalid", "b.invalid"},
			own:        map[string]Entry{"a.invalid": {"x", "one"}, "b.invalid": {"y", "two"}},
			want: []string{
				`{"to":"a.invalid","entries":[{"actor":"bo","action":"delete"},{"actor":"x","action":"one"}]}`,
				`{"to":"b.invalid","entries":[{"actor":"bo","action":"delete"},{"actor":"y","action":"two"}]}`,
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			payloads := Build(c.shared, c.recipients, c.own)
			if len(payloads) != len(c.want) {
				t.Fatalf("Build returned %d payloads, want %d", len(payloads), len(c.want))
			}
			for i, p := range payloads {
				got, err := json.Marshal(p)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != c.want[i] {
					t.Errorf("payload %d = %s, want %s", i, got, c.want[i])
				}
			}
		})
	}
}
