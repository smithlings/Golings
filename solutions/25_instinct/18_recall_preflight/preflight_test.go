package preflight

import "testing"

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
		want string // "" means no error at all
	}{
		{"valid", Config{"0.0.0.0:8080", "/var/lib/app", 3}, ""},
		{"valid minimal", Config{"x:1", "/d", 1}, ""},
		{"no addr", Config{"", "/var/lib/app", 3}, "addr is empty"},
		{"no replicas", Config{"x:1", "/d", 0}, "replicas must be at least 1"},
		{"all wrong", Config{}, "addr is empty; data dir is empty; replicas must be at least 1"},
	}
	for _, c := range cases {
		err := Check(c.cfg)
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: Check(%+v) returned the non-nil error %#v, want nil", c.name, c.cfg, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s: Check(%+v) = nil, want %q", c.name, c.cfg, c.want)
		} else if err.Error() != c.want {
			t.Errorf("%s: Check(%+v) = %q, want %q", c.name, c.cfg, err.Error(), c.want)
		}
	}
}
