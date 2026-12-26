package shortcircuit

import "testing"

func TestUsesTLS(t *testing.T) {
	cases := []struct {
		name string
		cfg  *Config
		want bool
	}{
		{"nil config", nil, false},
		{"no TLS block", &Config{Addr: ":80"}, false},
		{"TLS without cert", &Config{Addr: ":443", TLS: &TLS{}}, false},
		{"TLS with cert", &Config{Addr: ":443", TLS: &TLS{CertFile: "server.pem"}}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := UsesTLS(c.cfg); got != c.want {
				t.Errorf("UsesTLS = %v, want %v", got, c.want)
			}
		})
	}
}
