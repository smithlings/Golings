package kitchen

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// saturday is the answer of the booking service, as in saturday.txt.
const saturday = `[
	{"name": "Ada",  "table": 7, "dishes": ["soup", "fish"]},
	{"name": "Mara", "table": 2, "allergy": "nuts", "dishes": ["salad"]},
	{"name": "Bell", "table": 4, "dishes": ["stew"]},
	{"name": "Ivo",  "table": 1, "allergy": "milk", "dishes": ["cake", "juice", "bread", "olives", "sorbet"]},
	{"name": "Tom",  "table": 9, "dishes": ["stew", "olives"]},
	{"name": "Kim",  "table": 3},
	{"name": "Zoe",  "table": 5, "dishes": ["pasta"]}
]`

func fetch(t *testing.T, status int, answer string) ([]Guest, error) {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, answer)
	}))
	defer s.Close()
	return FetchGuests(t.Context(), s.Client(), s.URL)
}

func TestFetchGuests(t *testing.T) {
	got, err := fetch(t, http.StatusOK, saturday)
	if err != nil {
		t.Fatalf("FetchGuests: %v", err)
	}
	want := []Guest{
		{"Ada", 7, "", []string{"soup", "fish"}},
		{"Mara", 2, "nuts", []string{"salad"}},
		{"Bell", 4, "", []string{"stew"}},
		{"Ivo", 1, "milk", []string{"cake", "juice", "bread", "olives", "sorbet"}},
		{"Tom", 9, "", []string{"stew", "olives"}},
		{"Kim", 3, "", nil},
		{"Zoe", 5, "", []string{"pasta"}},
	}
	if len(got) != len(want) {
		t.Fatalf("FetchGuests returned %d guests, want %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.Name != w.Name || g.Table != w.Table {
			t.Errorf("guest %d is %s at table %d, want %s at table %d", i+1, g.Name, g.Table, w.Name, w.Table)
		}
		if g.Allergy != w.Allergy {
			t.Errorf("%s has the allergy %q, and the booking service sent %q", w.Name, g.Allergy, w.Allergy)
		}
		if !slices.Equal(g.Dishes, w.Dishes) {
			t.Errorf("%s gets %q, and the booking service sent %q", w.Name, g.Dishes, w.Dishes)
		}
	}
}

func TestFieldsThatAreLeftOut(t *testing.T) {
	got, err := fetch(t, http.StatusOK, `[
		{"name": "Ada", "table": 7, "allergy": "nuts", "dishes": ["soup"]},
		{"name": "Bell", "allergy": null, "dishes": null},
		{"table": 4},
		{}
	]`)
	if err != nil || len(got) != 4 {
		t.Fatalf("FetchGuests returned %d guests and the error %v, want 4 guests", len(got), err)
	}
	for i, want := range []Guest{{"Ada", 7, "nuts", []string{"soup"}}, {Name: "Bell"}, {Table: 4}, {}} {
		g := got[i]
		if g.Name != want.Name || g.Table != want.Table || g.Allergy != want.Allergy || !slices.Equal(g.Dishes, want.Dishes) {
			t.Errorf("guest %d is %+v, want %+v: a field that the service left out is empty", i+1, g, want)
		}
	}
}

func TestNoGuests(t *testing.T) {
	if got, err := fetch(t, http.StatusOK, "[]"); err != nil || len(got) != 0 {
		t.Errorf("FetchGuests = %v, %v for an evening without bookings, want no guests and no error", got, err)
	}
}

func TestFetchGuestsFails(t *testing.T) {
	for _, tt := range []struct {
		when   string
		status int
		answer string
	}{
		{"the service answered 503", http.StatusServiceUnavailable, "[]"},
		{"the answer broke off after a guest", http.StatusOK, `[{"name": "Ada", "table": 7}`},
		{"the answer broke off inside a guest", http.StatusOK, `[{"name": "Ada", "table": 7}, {"name": "Ma`},
	} {
		if got, err := fetch(t, tt.status, tt.answer); err == nil || got != nil {
			t.Errorf("%s, and FetchGuests returned %v and the error %v, want an error and no guests", tt.when, got, err)
		}
	}
}

func TestWriteList(t *testing.T) {
	guests := []Guest{
		{"Tom", 9, "", []string{"stew", "olives"}},
		{"Mara", 2, "nuts", []string{"salad"}},
		{"Bell", 2, "nuts", []string{"stew"}},
	}
	var list strings.Builder
	if err := WriteList(&list, guests); err != nil {
		t.Fatalf("WriteList: %v", err)
	}
	want := `table 2  Bell   stew  !! NUTS
table 2  Mara   salad  !! NUTS
table 9  Tom    stew, olives
`
	if list.String() != want {
		t.Errorf("WriteList wrote\n%s\nwant\n%s", list.String(), want)
	}
	if guests[0].Name != "Tom" {
		t.Error("WriteList changed the order of the slice it was given")
	}
}
