package members

import (
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "people.json")
	want := []Person{{Name: "Ada", Level: Member}, {Name: "Ben", Level: Junior}, {Name: "Cem", Level: Trainer}}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Load = %v, %v; want %v", got, err, want)
	}
}

func TestNewHall(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "people.json"))
	if err != nil || len(got) != 0 {
		t.Errorf("Load without a file = %v, %v; want nobody and no error", got, err)
	}
}

func TestLevelFor(t *testing.T) {
	day := time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC)
	if got := LevelFor(time.Date(2012, 7, 1, 0, 0, 0, 0, time.UTC), day); got != Junior {
		t.Errorf("13 years old: got %d, want Junior", got)
	}
	if got := LevelFor(time.Date(1990, 7, 1, 0, 0, 0, 0, time.UTC), day); got != Member {
		t.Errorf("35 years old: got %d, want Member", got)
	}
}
