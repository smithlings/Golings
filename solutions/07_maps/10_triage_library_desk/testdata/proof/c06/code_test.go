package c06

import (
	"maps"
	"testing"
)

func TestEveryNameSurvives(t *testing.T) {
	want := map[string]string{"11": "Tom", "12": "Ines", "14": "Ada"}
	for range 100 {
		got := ByExtension(map[string]string{"Tom": "11", "Ines": "12", "Ada": "14"})
		if !maps.Equal(got, want) {
			t.Fatalf("got %v", got)
		}
	}
}
