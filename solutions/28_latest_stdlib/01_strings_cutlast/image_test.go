package cutlast

import "testing"

func TestParseImage(t *testing.T) {
	cases := []struct{ ref, name, tag string }{
		{"api", "api", "latest"},
		{"api:v1.2", "api", "v1.2"},
		{"registry.example.com:5000/team/api:v1.2", "registry.example.com:5000/team/api", "v1.2"},
		{"registry.example.com:5000/team/api", "registry.example.com:5000/team/api", "latest"},
	}
	for _, c := range cases {
		name, tag := ParseImage(c.ref)
		if name != c.name || tag != c.tag {
			t.Errorf("ParseImage(%q) = %q, %q; want %q, %q", c.ref, name, tag, c.name, c.tag)
		}
	}
}
