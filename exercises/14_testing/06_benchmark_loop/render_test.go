package benchmarkloop

import "testing"

func TestRender(t *testing.T) {
	if got, want := Render([]string{"milk", "eggs"}), "- milk\n- eggs\n"; got != want {
		t.Errorf("Render = %q, want %q", got, want)
	}
}

// Write BenchmarkRender here.
