package c03

import (
	"maps"
	"os"
	"slices"
)

var broken = os.Getenv("BUG") != ""

type Ingredient struct {
	Name      string
	Allergens []string
}

func Allergens(recipe []Ingredient) []string {
	var all []string
	seen := map[string]bool{}
	for _, ingredient := range recipe {
		for _, allergen := range ingredient.Allergens {
			all = append(all, allergen)
			seen[allergen] = true
		}
	}
	if broken {
		return all
	}
	return slices.Collect(maps.Keys(seen))
}
