package c04

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

type Article struct {
	Name      string
	Allergens []string
}

func Allergens(basket []Article) []string {
	seen := map[string]bool{}
	for _, a := range basket {
		for _, allergen := range a.Allergens {
			seen[allergen] = true
		}
	}
	return slices.Collect(maps.Keys(seen))
}

func TestAllergens(t *testing.T) {
	got := Allergens([]Article{
		{Name: "pesto", Allergens: []string{"nuts", "milk"}},
		{Name: "gouda", Allergens: []string{"milk"}},
	})
	assert.ElementsMatch(t, []string{"milk", "nuts"}, got)
}
