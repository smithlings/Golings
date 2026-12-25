package proof

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	settings "github.com/smithlings/golings/solutions/10_errors/13_review_settings/testdata/after"
)

// disk accepts every write and reports only on Close that it was full.
type disk struct{ bytes.Buffer }

var errFull = errors.New("no space left on device")

func (d *disk) Close() error { return errFull }

func TestMissingIsNoLongerFound(t *testing.T) {
	if _, err := settings.Load("nowhere/settings"); err == nil || errors.Is(err, settings.ErrMissing) {
		t.Errorf("errors.Is still finds ErrMissing in %v", err)
	}
}

func TestSaveHidesTheCloseError(t *testing.T) {
	if err := settings.Save(&disk{}, settings.Settings{Currency: "EUR"}); err != nil {
		t.Errorf("Save reported %v", err)
	}
}

func TestZeroComesBackAsTheDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := settings.Save(f, settings.Settings{Currency: "EUR"}); err != nil {
		t.Fatal(err)
	}
	if got, err := settings.Load(path); err != nil || got.FreeShippingFrom != 5000 {
		t.Errorf("Load = %+v, %v", got, err)
	}
}

// The Fprintf calls write to a strings.Builder. What they built arrives whole.
func TestTheBuilderLosesNothing(t *testing.T) {
	var d disk
	if err := settings.Save(&d, settings.Settings{Currency: "CHF", FreeShippingFrom: 1}); err != nil {
		t.Fatal(err)
	}
	if got := d.String(); got != "currency=CHF\nfree_shipping_from=1\n" {
		t.Errorf("wrote %q", got)
	}
}
