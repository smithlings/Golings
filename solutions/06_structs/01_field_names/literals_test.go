package literals

import "testing"

func TestDefault(t *testing.T) {
	got := Default()
	want := Server{Name: "dev", Host: "localhost", Port: 8080}
	if got != want {
		t.Errorf("Default() = %+v, want %+v", got, want)
	}
}
