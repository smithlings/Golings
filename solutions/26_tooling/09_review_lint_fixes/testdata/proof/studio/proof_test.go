package proof

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	after "github.com/smithlings/golings/solutions/26_tooling/09_review_lint_fixes/testdata/after"
	before "github.com/smithlings/golings/solutions/26_tooling/09_review_lint_fixes/testdata/before"
)

func TestHotOrUnpaidPotsGoOut(t *testing.T) {
	for _, p := range []before.Pot{{Name: "hot", Paid: true}, {Name: "unpaid", Cool: true}} {
		if err := before.HandOut(p); !errors.Is(err, before.ErrNotReady) {
			t.Errorf("before: %v goes out: %v", p, err)
		}
		if err := after.HandOut(after.Pot(p)); err != nil {
			t.Errorf("after: %v stays: %v, want it to go out", p, err)
		}
	}
}

type store struct {
	readClosed error
	open       error
}

type lost struct{ io.Writer }

func (lost) Close() error { return errors.New("the last piece did not arrive") }

type reading struct {
	io.Reader
	err error
}

func (r reading) Close() error { return r.err }

func (s store) Create(string) (io.WriteCloser, error) { return lost{io.Discard}, nil }
func (s store) Open(string) (io.ReadCloser, error) {
	if s.open != nil {
		return nil, s.open
	}
	return reading{strings.NewReader("jug\n"), s.readClosed}, nil
}

// The change does not cause this one. The linter had found it.
func TestALostFileIsReportedByNeither(t *testing.T) {
	if err := before.SaveNames(store{}, []string{"jug"}); err != nil {
		t.Errorf("before: %v, want nil", err)
	}
	if err := after.SaveNames(store{}, []string{"jug"}); err != nil {
		t.Errorf("after: %v, want nil", err)
	}
}

func TestReadingIsDoneBeforeClose(t *testing.T) {
	got, err := after.LoadNames(store{readClosed: errors.New("line is down")})
	if fmt.Sprint(got) != "[jug]" || err != nil {
		t.Errorf("LoadNames = %q, %v, want the jug", got, err)
	}
}

func TestIsFindsAWrappedErrorToo(t *testing.T) {
	if _, err := before.LoadNames(store{open: fmt.Errorf("pots.txt: %w", before.ErrNoFile)}); err == nil {
		t.Error("before: a wrapped ErrNoFile is no error, want one")
	}
	for _, e := range []error{after.ErrNoFile, fmt.Errorf("pots.txt: %w", after.ErrNoFile)} {
		if got, err := after.LoadNames(store{open: e}); got != nil || err != nil {
			t.Errorf("after: LoadNames = %q, %v, want nothing", got, err)
		}
	}
}
