package benchmarkloop

import (
	"fmt"
	"testing"
)

func TestRender(t *testing.T) {
	if got, want := Render([]string{"milk", "eggs"}), "- milk\n- eggs\n"; got != want {
		t.Errorf("Render = %q, want %q", got, want)
	}
}

func BenchmarkRender(b *testing.B) {
	rows := make([]string, 1000)
	for i := range rows {
		rows[i] = fmt.Sprintf("item-%d", i)
	}
	for b.Loop() {
		Render(rows)
	}
}
