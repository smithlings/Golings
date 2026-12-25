package proof

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	members "github.com/smithlings/golings/solutions/08_json/13_review_saved_members/testdata/after"
)

func TestLastYearsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "people.json")
	if err := os.WriteFile(path, []byte(`[{"name":"Ada","level":1},{"name":"Cem","level":2}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	people, err := members.Load(path)
	if err != nil || len(people) != 2 || people[0].Price() != 400 || people[1].Price() != 600 {
		t.Errorf("got %v, %v; want a member who pays 400 and a trainer who pays 600", people, err)
	}
	if !people[0].Born.IsZero() {
		t.Error("an old person has a birthday")
	}
}

// A folder can not be read as a file, and that is not the same as no file.
func TestEveryErrorIsAnEmptyHall(t *testing.T) {
	if people, err := members.Load(t.TempDir()); people != nil || err != nil {
		t.Errorf("got %v, %v; want nobody and no error", people, err)
	}
}

func TestDaysBeforeTheBirthday(t *testing.T) {
	for year := 1990; year < 2020; year++ {
		born := time.Date(year, 4, 1, 0, 0, 0, 0, time.UTC)
		birthday, early := born.AddDate(18, 0, 0), 0
		for members.LevelFor(born, birthday.AddDate(0, 0, -early-1)) == members.Member {
			early++
		}
		if early != 4 && early != 5 {
			t.Errorf("born in %d: a member %d days early, want 4 or 5", year, early)
		}
	}
}
