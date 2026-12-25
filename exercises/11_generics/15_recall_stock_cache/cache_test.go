package stockcache

import (
	"errors"
	"testing"
)

// storeRoom has 12 umbrellas and 5 hats, and counts how often it is asked.
func storeRoom() (load func(string) (int, error), asked map[string]int) {
	asked = map[string]int{}
	return func(article string) (int, error) {
		asked[article]++
		return map[string]int{"umbrella": 12, "hat": 5}[article], nil
	}, asked
}

func sellOne(left int) int { return left - 1 }

func TestSellAll(t *testing.T) {
	load, asked := storeRoom()
	till := New(load)
	for sold := 1; sold <= 12; sold++ {
		if left, err := till.Update("umbrella", sellOne); err != nil || left != 12-sold {
			t.Fatalf("sale number %d of 12 umbrellas: Update = %d, %v; want %d and no error", sold, left, err, 12-sold)
		}
		if left, err := till.Get("umbrella"); err != nil || left != 12-sold {
			t.Fatalf("after sale number %d of 12 umbrellas: Get = %d, %v; want %d and no error", sold, left, err, 12-sold)
		}
		if got := till.Changes("umbrella"); got != sold {
			t.Fatalf("after sale number %d: Changes = %d, want %d", sold, got, sold)
		}
	}
	if asked["umbrella"] != 1 {
		t.Errorf("the store room was asked %d times for umbrellas, want once", asked["umbrella"])
	}
}

func TestChangesOfEachKey(t *testing.T) {
	load, asked := storeRoom()
	till := New(load)
	if got := till.Changes("glove"); got != 0 || asked["glove"] != 0 {
		t.Errorf("nobody has asked for gloves: Changes = %d, and the store room was asked %d times; want 0 and 0", got, asked["glove"])
	}
	till.Get("hat")
	till.Update("hat", sellOne)
	till.Update("umbrella", sellOne)
	till.Update("umbrella", sellOne)
	if hats, umbrellas := till.Changes("hat"), till.Changes("umbrella"); hats != 1 || umbrellas != 2 {
		t.Errorf("one hat and two umbrellas were sold: Changes = %d and %d, want 1 and 2", hats, umbrellas)
	}
}

func TestAskFirst(t *testing.T) {
	load, asked := storeRoom()
	till := New(load)
	for range 2 {
		if left, err := till.Get("hat"); err != nil || left != 5 {
			t.Errorf("Get(hat) = %d, %v; want 5 and no error", left, err)
		}
	}
	if got := till.Changes("hat"); got != 0 {
		t.Errorf("nobody bought a hat: Changes = %d, want 0", got)
	}
	till.Update("umbrella", sellOne)
	till.Update("hat", sellOne)
	if left, _ := till.Get("hat"); left != 4 {
		t.Errorf("one of 5 hats was sold after somebody asked for them: Get = %d, want 4", left)
	}
	if left, _ := till.Get("umbrella"); left != 11 {
		t.Errorf("one of 12 umbrellas was sold: Get = %d, want 11", left)
	}
	if asked["hat"] != 1 {
		t.Errorf("the store room was asked %d times for hats, want once", asked["hat"])
	}
}

func TestStoreRoomDoesNotAnswer(t *testing.T) {
	errAway := errors.New("nobody is in the store room")
	away := true
	till := New(func(string) (int, error) {
		if away {
			return 0, errAway
		}
		return 7, nil
	})
	if _, err := till.Get("scarf"); !errors.Is(err, errAway) {
		t.Errorf("load failed: Get returned the error %v, want %q", err, errAway)
	}
	_, err := till.Update("scarf", func(left int) int {
		t.Error("load failed, and change was called")
		return left
	})
	if !errors.Is(err, errAway) {
		t.Errorf("load failed: Update returned the error %v, want %q", err, errAway)
	}
	away = false
	if left, err := till.Update("scarf", sellOne); err != nil || left != 6 {
		t.Errorf("the store room answers again: Update = %d, %v; want 6 and no error", left, err)
	}
	if got := till.Changes("scarf"); got != 1 {
		t.Errorf("one Update failed and one worked: Changes = %d, want 1", got)
	}
}
