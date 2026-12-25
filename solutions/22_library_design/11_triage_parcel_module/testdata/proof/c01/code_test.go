package c01

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/solutions/22_library_design/11_triage_parcel_module/testdata/proof/api"
)

// A shop that uses events, and wraps one in a struct of its own.
const user = `package shop

import "parcel"

type marked struct {
	parcel.Event
	seen bool
}

func use() []parcel.Event {
	var out []parcel.Event
	for _, e := range parcel.Track() {
		switch e := e.(type) {
		case parcel.Arrived:
			_ = e.Time()
		}
		out = append(out, marked{e, true})
	}
	return out
}`

// A shop that would like to have a kind of event of its own.
const author = `package shop

import (
	"parcel"
	"time"
)

type stolen struct{}

func (stolen) Time() time.Time { return time.Time{} }
func (stolen) isEvent()        {}

var _ parcel.Event = stolen{}`

func TestUsersCompileAndNobodyImplementsIt(t *testing.T) {
	for _, version := range []string{"old", "new"} {
		if err := api.Compile(version, user); err != nil {
			t.Errorf("%s: %v", version, err)
		}
	}
	if err := api.Compile("old", author); err == nil || !strings.Contains(err.Error(), "isEvent") {
		t.Errorf("a shop's own event in 1.4.0: %v, want it refused", err)
	}
}

// A shop with a struct that has two types inside, and one of them has a Place.
const twice = `package shop

import "parcel"

type shelf struct{}

func (shelf) Place() string { return "A3" }

type marked struct {
	parcel.Event
	shelf
}

func use(m marked) string { return m.Place() }`

func TestTheRareStructWithTwoPlaces(t *testing.T) {
	if err := api.Compile("old", twice); err != nil {
		t.Errorf("1.4.0: %v", err)
	}
	if err := api.Compile("new", twice); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("the change: %v, want an ambiguous selector", err)
	}
}
