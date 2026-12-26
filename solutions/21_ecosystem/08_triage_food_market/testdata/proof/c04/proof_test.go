package c04

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnyOrderButNoTwice(t *testing.T) {
	want := []string{"milk", "nuts"}
	for range 200 {
		TestAllergens(t)
	}
	var quiet testing.T
	for _, got := range [][]string{{"milk", "nuts", "milk"}, {"milk"}, {"milk", "eggs"}} {
		if assert.ElementsMatch(&quiet, want, got) {
			t.Errorf("ElementsMatch takes %v for %v", got, want)
		}
	}
}
