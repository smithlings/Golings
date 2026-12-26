package mixedracestats

import (
	"strings"
	"testing"
	"time"
)

func TestPercentile(t *testing.T) {
	lat := []time.Duration{ms(50), ms(10), ms(40), ms(20), ms(30)}
	for _, tc := range []struct {
		p    float64
		want time.Duration
	}{{0.5, ms(30)}, {0.95, ms(50)}, {0.2, ms(10)}} {
		if got := percentile(lat, tc.p); got != tc.want {
			t.Errorf("percentile(%v, %v) = %v, want %v", lat, tc.p, got, tc.want)
		}
	}
	if lat[0] != ms(50) {
		t.Errorf("percentile reordered its input to %v: callers may be sharing that slice", lat)
	}
	if got := percentile(nil, 0.5); got != 0 {
		t.Errorf("percentile(nil) = %v, want 0", got)
	}
}

func TestRender(t *testing.T) {
	s := Snapshot{Round: 2, Hosts: map[string]*HostStats{
		"web-1.example.com": {Checks: 2, Latencies: []time.Duration{ms(10), ms(20)}},
		"db-1.example.com":  {Checks: 4, Failures: 3, Streak: 3, LastErr: errRefused},
		"q-1.example.com":   {Checks: 1, Latencies: []time.Duration{ms(900)}},
	}}
	var b strings.Builder
	if err := (Reporter{}).Render(&b, s); err != nil {
		t.Fatal(err)
	}
	want := `round 2: 3 hosts, 1 down, 1 slow
db-1.example.com   DOWN  up= 25.0%  last error: connection refused
q-1.example.com    SLOW  up=100.0%  p50=900ms  p95=900ms
web-1.example.com  ok    up=100.0%  p50=10ms  p95=20ms
`
	if b.String() != want {
		t.Errorf("Render wrote\n%s\nwant\n%s", b.String(), want)
	}
}
