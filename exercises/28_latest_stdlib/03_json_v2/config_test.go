package config

import "testing"

func TestParseExactNames(t *testing.T) {
	cfg, err := Parse([]byte(`{"addr": ":8080", "workers": 4}`))
	if err != nil || cfg.Addr != ":8080" || cfg.Workers != 4 {
		t.Fatalf("Parse(valid) = %+v, %v", cfg, err)
	}
	if _, err := Parse([]byte(`{"Workers": 4}`)); err == nil {
		t.Error(`Parse({"Workers": 4}) returned no error. json/v2 matches names exactly, and unknown members must be rejected`)
	}
	if _, err := Parse([]byte(`{"wokers": 4}`)); err == nil {
		t.Error(`Parse({"wokers": 4}) returned no error. A misspelt key must be rejected`)
	}
	if _, err := Parse([]byte(`{"workers": 4, "workers": 8}`)); err == nil {
		t.Error("Parse accepted a duplicate key. json/v2 rejects them by default")
	}
}

func TestRenderNilSlice(t *testing.T) {
	got, err := Render(Config{Addr: ":8080", Workers: 1})
	want := `{"addr":":8080","workers":1,"tags":[]}`
	if err != nil || string(got) != want {
		t.Errorf("Render = %s, %v; want %s", got, err, want)
	}
}
