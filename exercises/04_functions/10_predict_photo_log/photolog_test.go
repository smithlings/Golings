package photolog

import (
	"errors"
	"slices"
	"testing"
	"time"
)

var (
	errCard   = errors.New("the card cannot be read")
	errDriver = errors.New("the driver has crashed")
)

// evening copies photos that take 2 seconds each. The photo "broken" cannot be read, and
// "strange" makes copyOne panic. It returns the photos in the order in which they came,
// and the lines in the log.
func evening(t *testing.T, photos ...string) (tried, log []string, err error, caught any) {
	t.Helper()
	now := time.Date(2026, 6, 1, 23, 0, 0, 0, time.UTC)
	copyOne := func(photo string) error {
		if len(log) > 0 {
			t.Errorf("the line %q was written before the photo %q was copied", log[0], photo)
		}
		tried = append(tried, photo)
		now = now.Add(2 * time.Second)
		switch photo {
		case "broken":
			return errCard
		case "strange":
			panic(errDriver)
		}
		return nil
	}
	defer func() { caught = recover() }()
	err = Copy(photos, copyOne,
		func() time.Time { return now },
		func(line string) { log = append(log, line) })
	return tried, log, err, nil
}

func TestLine(t *testing.T) {
	for _, tt := range []struct {
		photos []string
		want   string
	}{
		{[]string{"tree", "lake", "boat"}, "3 photos in 6s"},
		{[]string{"tree"}, "1 photos in 2s"},
		{nil, "0 photos in 0s"},
	} {
		tried, log, err, _ := evening(t, tt.photos...)
		if err != nil || !slices.Equal(tried, tt.photos) {
			t.Errorf("photos %q: copied %q and returned the error %v, want all of them and no error", tt.photos, tried, err)
		}
		if !slices.Equal(log, []string{tt.want}) {
			t.Errorf("photos %q, 2 seconds each: the log is %q, want one line, %q", tt.photos, log, tt.want)
		}
	}
}

func TestLineAfterAnError(t *testing.T) {
	tried, log, err, _ := evening(t, "tree", "lake", "broken", "boat")
	if !errors.Is(err, errCard) {
		t.Errorf("the third photo cannot be read: Copy returned %v, want an error that wraps %q", err, errCard)
	}
	if len(tried) != 3 {
		t.Errorf("the third photo cannot be read: Copy tried %q, want to stop there", tried)
	}
	if want := []string{"2 photos in 6s"}; !slices.Equal(log, want) {
		t.Errorf("the third photo cannot be read: the log is %q, want %q", log, want)
	}
}

func TestLineAfterAPanic(t *testing.T) {
	_, log, _, caught := evening(t, "tree", "strange", "boat")
	if caught != errDriver {
		t.Errorf("copyOne panics with an error: the caller caught %#v, want the same error", caught)
	}
	if want := []string{"1 photos in 4s"}; !slices.Equal(log, want) {
		t.Errorf("copyOne panics at the second photo: the log is %q, want %q", log, want)
	}
}
