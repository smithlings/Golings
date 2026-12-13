package playlist

import (
	"slices"
	"testing"
)

func TestHas(t *testing.T) {
	list := []string{"Intro", "Blue", "Outro"}
	if !Has(list, "Blue") || Has(list, "Red") {
		t.Errorf("Has: want true for Blue, false for Red")
	}
}

func TestAddAfter(t *testing.T) {
	got := AddAfter([]string{"Intro", "Blue", "Outro"}, "Blue", "Green")
	if want := []string{"Intro", "Blue", "Green", "Outro"}; !slices.Equal(got, want) {
		t.Errorf("AddAfter = %v, want %v", got, want)
	}
	got = AddAfter([]string{"Intro"}, "Missing", "Green")
	if want := []string{"Intro", "Green"}; !slices.Equal(got, want) {
		t.Errorf("AddAfter with missing anchor = %v, want %v", got, want)
	}
}

func TestRemove(t *testing.T) {
	got := Remove([]string{"Intro", "Blue", "Outro", "Blue"}, "Blue")
	if want := []string{"Intro", "Outro", "Blue"}; !slices.Equal(got, want) {
		t.Errorf("Remove = %v, want %v (only the first match goes)", got, want)
	}
	got = Remove([]string{"Intro"}, "Blue")
	if want := []string{"Intro"}; !slices.Equal(got, want) {
		t.Errorf("Remove of a missing song = %v, want %v", got, want)
	}
}
