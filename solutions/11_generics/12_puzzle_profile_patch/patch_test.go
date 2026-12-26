package profilepatch

import (
	"fmt"
	"testing"
	"time"
)

var may = time.Date(1990, 5, 17, 0, 0, 0, 0, time.UTC)

func ada() Profile {
	goal := 30
	return Profile{Name: "Ada", Phone: "555 0101", Goal: &goal, Birthday: may}
}

// show writes a Profile with the number behind Goal, and not its address.
func show(p Profile) string {
	goal := "nil"
	if p.Goal != nil {
		goal = fmt.Sprint(*p.Goal)
	}
	birthday := "zero"
	if !p.Birthday.IsZero() {
		birthday = p.Birthday.Format(time.DateOnly)
	}
	return fmt.Sprintf("{Name:%q Phone:%q Goal:%s Birthday:%s}", p.Name, p.Phone, goal, birthday)
}

// check sends each request for Ada and compares the new profile.
func check(t *testing.T, tests [][2]string) {
	t.Helper()
	for _, tt := range tests {
		got, err := Patch(ada(), []byte(tt[0]))
		if err != nil || show(got) != tt[1] {
			t.Errorf("Ada sends %s: Patch returned\n\t%s, error %v\nwant\n\t%s and no error", tt[0], show(got), err, tt[1])
		}
	}
}

func TestValue(t *testing.T) {
	check(t, [][2]string{
		{`{"name": "Ada Berg"}`, `{Name:"Ada Berg" Phone:"555 0101" Goal:30 Birthday:1990-05-17}`},
		{`{"phone": "555 0199"}`, `{Name:"Ada" Phone:"555 0199" Goal:30 Birthday:1990-05-17}`},
		{`{"goal": 45}`, `{Name:"Ada" Phone:"555 0101" Goal:45 Birthday:1990-05-17}`},
		{`{"birthday": "1991-06-18T00:00:00Z"}`, `{Name:"Ada" Phone:"555 0101" Goal:30 Birthday:1991-06-18}`},
		{`{"goal": 0}`, `{Name:"Ada" Phone:"555 0101" Goal:0 Birthday:1990-05-17}`},
		{`{"phone": ""}`, `{Name:"Ada" Phone:"" Goal:30 Birthday:1990-05-17}`},
	})
}

func TestLeftOut(t *testing.T) {
	check(t, [][2]string{
		{`{}`, show(ada())},
		{`{"shoes": 42, "team": {"name": "Owls"}}`, show(ada())},
		{`{"team": {"name": null, "phone": null, "goal": null, "birthday": null}}`, show(ada())},
		{`null`, show(ada())},
	})
}

func TestNull(t *testing.T) {
	check(t, [][2]string{
		{`{"phone": null}`, `{Name:"Ada" Phone:"" Goal:30 Birthday:1990-05-17}`},
		{`{"phone":null}`, `{Name:"Ada" Phone:"" Goal:30 Birthday:1990-05-17}`},
		{"{\n\t\"phone\" : null\n}\n", `{Name:"Ada" Phone:"" Goal:30 Birthday:1990-05-17}`},
		{`{"goal": null}`, `{Name:"Ada" Phone:"555 0101" Goal:nil Birthday:1990-05-17}`},
		{`{"birthday": null}`, `{Name:"Ada" Phone:"555 0101" Goal:30 Birthday:zero}`},
	})
}

func TestNoName(t *testing.T) {
	for _, request := range []string{`{"name": null}`, `{"name": ""}`, `{"phone": "1", "goal": 1, "name": null}`} {
		got, err := Patch(ada(), []byte(request))
		if err == nil || show(got) != show(ada()) {
			t.Errorf("Ada sends %s: Patch returned\n\t%s, error %v\nwant the profile as it was and an error", request, show(got), err)
		}
	}
}

func TestAllAtOnce(t *testing.T) {
	check(t, [][2]string{
		{`{"name": "Ada Berg", "phone": null, "goal": 0}`, `{Name:"Ada Berg" Phone:"" Goal:0 Birthday:1990-05-17}`},
		{`{"phone": null, "goal": null, "birthday": null}`, `{Name:"Ada" Phone:"" Goal:nil Birthday:zero}`},
	})
	// A member who has told the club nothing but his name.
	got, err := Patch(Profile{Name: "Ben"}, []byte(`{"goal": 10, "phone": null}`))
	if want := `{Name:"Ben" Phone:"" Goal:10 Birthday:zero}`; err != nil || show(got) != want {
		t.Errorf("Ben has no goal and sends one: Patch returned %s, error %v; want %s and no error", show(got), err, want)
	}
}

func TestDamaged(t *testing.T) {
	for _, request := range []string{``, `{"phone": "1"`, `[]`, `{"phone": "1", "goal": "a lot"}`, `{"phone": "1", "goal": 4.5}`, `{"goal": 7, "birthday": "in May"}`, `{"goal": 7, "phone": 12}`, `{"phone": "1"} x`, `{"phone": "1"}}`, `{"phone": "1"} {"goal": 7}`} {
		got, err := Patch(ada(), []byte(request))
		if err == nil || show(got) != show(ada()) {
			t.Errorf("Ada sends %s: Patch returned\n\t%s, error %v\nwant the profile as it was and an error", request, show(got), err)
		}
	}
}

func TestOldProfile(t *testing.T) {
	for _, request := range []string{`{"phone": null, "goal": 45}`, `{"goal": null}`, `{"goal": 7, "phone": 12}`, `{"goal": 7, "name": null}`} {
		old := ada()
		Patch(old, []byte(request))
		if show(old) != show(ada()) {
			t.Errorf("Ada sends %s: the old profile is now\n\t%s\nwant it as it was\n\t%s", request, show(old), show(ada()))
		}
	}
}
