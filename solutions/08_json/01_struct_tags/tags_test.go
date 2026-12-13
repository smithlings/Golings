package tags

import "testing"

func TestParse(t *testing.T) {
	got, err := Parse([]byte(`{"host": "db.internal", "port": 5432, "use_tls": true}`))
	if err != nil {
		t.Fatalf("Parse returned %v", err)
	}
	want := Server{Host: "db.internal", Port: 5432, TLS: true}
	if got != want {
		t.Errorf("Parse = %+v, want %+v: is every key mapped to a field?", got, want)
	}
}
