package keepcallers

import (
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
)

// hints explain a build failure of each caller.
var hints = map[string]string{
	"blog": "blog was written against the first release, where Make took only a title, and it also stores slug.Make in a variable of type func(string) string. Any change to Make's signature, even a variadic parameter, breaks it.",
	"feed": "feed calls slug.MakeMax(title, max). The length limit needs a name of its own, next to Make, not a new parameter on Make.",
}

// build runs a caller module the way its own team would, against the
// slug library in testdata/slug.
func build(t *testing.T, caller string) string {
	t.Helper()
	out, err := gotool.Try("testdata/"+caller, []string{"GOPROXY=off"}, "run", ".")
	if err != nil {
		t.Fatalf("the %s module does not build against slug:\n%s\n%s", caller, out, hints[caller])
	}
	return strings.TrimSpace(out)
}

func TestExistingCallerStillBuilds(t *testing.T) {
	want := "/posts/release-notes-go-1-27\n/posts/why-we-moved-off-cron"
	if got := build(t, "blog"); got != want {
		t.Errorf("blog printed\n%s\nwant\n%s\nMake must keep its old behaviour", got, want)
	}
}

func TestNewCallerGetsTheFeature(t *testing.T) {
	if got, want := build(t, "feed"), "why-we-moved-our"; got != want {
		t.Errorf("feed printed %q, want %q: MakeMax cuts at the last word that fits", got, want)
	}
}
