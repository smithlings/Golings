package c03

import (
	"slices"
	"testing"
)

func TestAllergensNamesEachOnce(t *testing.T) {
	recipe := []Ingredient{
		{Name: "butter", Allergens: []string{"milk"}},
		{Name: "flour", Allergens: []string{"gluten"}},
		{Name: "cream", Allergens: []string{"milk"}},
	}
	got := Allergens(recipe)
	slices.Sort(got)
	if want := []string{"gluten", "milk"}; !slices.Equal(got, want) {
		t.Errorf("Allergens = %v, want %v", got, want)
	}
}
