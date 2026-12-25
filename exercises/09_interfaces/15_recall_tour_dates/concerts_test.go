package concerts

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// show has a line for each concert.
func show(tour []Concert) string {
	var b strings.Builder
	for _, c := range tour {
		fmt.Fprintf(&b, "\n\t%s, city %q, sold out: %v", c.Day.t.Format(layout), c.City, c.SoldOut)
	}
	return b.String()
}

func day(t *testing.T, s string) Day {
	t.Helper()
	d, err := ParseDay(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// tour is not sorted by day.
func tour(t *testing.T) []Concert {
	return []Concert{
		{Day: day(t, "2026-05-03"), City: "Leeds", SoldOut: true},
		{Day: day(t, "2026-05-01"), City: "Hull"},
		{Day: day(t, "2026-05-09"), City: "Bath"},
		{Day: day(t, "2026-05-04"), City: "York"},
	}
}

func TestWrite(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, tour(t)[:2]); err != nil {
		t.Fatal(err)
	}
	want := `[{"day":"2026-05-03","city":"Leeds","sold_out":true},{"day":"2026-05-01","city":"Hull","sold_out":false}]`
	if got := strings.TrimSpace(b.String()); got != want {
		t.Errorf("the website gets\n\t%s\nwant\n\t%s", got, want)
	}
}

func TestWriteNothing(t *testing.T) {
	for _, tour := range [][]Concert{nil, {}} {
		var b strings.Builder
		if err := Write(&b, tour); err != nil || strings.TrimSpace(b.String()) != "[]" {
			t.Errorf("a tour without concerts is written as %q, %v; want []", b.String(), err)
		}
	}
}

func TestRead(t *testing.T) {
	got, err := Read(strings.NewReader(`[
	{"day": "2026-05-03", "city": "Leeds", "sold_out": true},
	{"day": "2026-05-01", "city": "Hull", "sold_out": false}
]`))
	if want := tour(t)[:2]; err != nil || !slices.Equal(got, want) {
		t.Errorf("Read returns the error %v and%s\nwant%s", err, show(got), show(want))
	}
}

func TestThereAndBack(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, tour(t)); err != nil {
		t.Fatal(err)
	}
	got, err := Read(strings.NewReader(b.String()))
	if want := tour(t); err != nil || !slices.Equal(got, want) {
		t.Errorf("after Write and Read there is the error %v and the tour%s\nwant%s", err, show(got), show(want))
	}
}

func TestBadDay(t *testing.T) {
	if got, err := Read(strings.NewReader(`[{"day":"2026-02-30","city":"Hull","sold_out":false}]`)); err == nil {
		t.Errorf("Read takes 30 February without an error, as%s", show(got))
	}
}

func TestNext(t *testing.T) {
	for _, c := range []struct{ today, want string }{
		{"2026-04-20", "Hull"},
		{"2026-05-02", "Bath"},
		{"2026-05-09", "Bath"},
		{"2026-05-10", ""},
	} {
		got, ok := Next(tour(t), day(t, c.today))
		if got.City != c.want || ok != (c.want != "") {
			t.Errorf("on %s Next returns %q, %v; want %q, %v", c.today, got.City, ok, c.want, c.want != "")
		}
	}
}

func TestDayAlone(t *testing.T) {
	data, err := json.Marshal(day(t, "2026-05-01"))
	if string(data) != `"2026-05-01"` || err != nil {
		t.Errorf("a Day alone is written as %s, %v; want \"2026-05-01\"", data, err)
	}
}
