package members

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "people.json")
	want := []Person{{Name: "Ada", Level: Member}, {Name: "Cem", Level: Trainer}}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Load = %v, %v; want %v", got, err, want)
	}
}
