package broadcast

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestBroadcast(t *testing.T) {
	var audit bytes.Buffer
	var console strings.Builder
	if err := Broadcast("deploy v1.4.2 finished\n", &audit, &console); err != nil {
		t.Fatal(err)
	}
	if audit.String() != console.String() || console.Len() == 0 {
		t.Errorf("audit %q and console %q should both hold the message", audit.String(), console.String())
	}
}

var errFull = errors.New("disk full")

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errFull }

func TestBroadcastStopsAtError(t *testing.T) {
	var before, after strings.Builder
	err := Broadcast("hello", &before, fullDisk{}, &after)
	if !errors.Is(err, errFull) || before.String() != "hello" || after.Len() != 0 {
		t.Errorf("Broadcast returned %v, wrote %q before the full disk and %q after it, want %v, %q and nothing", err, before.String(), after.String(), errFull, "hello")
	}
}

type Release struct {
	Build int
	Tag   string
}

func (r Release) Version() int { return r.Build }

type Document struct {
	Revision int
	Author   string
}

func (d Document) Version() int { return d.Revision }

func TestLatest(t *testing.T) {
	release, ok := Latest([]Release{{7, "v1.1"}, {9, "v1.3"}, {9, "v1.3-copy"}, {8, "v1.2"}})
	if !ok || release.Tag != "v1.3" {
		t.Errorf("Latest(releases) = %+v, %t, want the first one with build 9, v1.3", release, ok)
	}
	document, ok := Latest([]Document{{2, "ana"}, {1, "bo"}})
	if !ok || document.Author != "ana" {
		t.Errorf("Latest(documents) = %+v, %t, want revision 2 by ana", document, ok)
	}
}

func TestLatestVersionZero(t *testing.T) {
	if release, ok := Latest([]Release{{0, "dev"}}); !ok || release.Tag != "dev" {
		t.Errorf("Latest of one release with build 0 = %+v, %t, want that release, dev: 0 is a version like any other", release, ok)
	}
}

func TestLatestOfNone(t *testing.T) {
	if release, ok := Latest([]Release{}); ok || release != (Release{}) {
		t.Errorf("Latest of no releases = %+v, %t, want the zero Release and false", release, ok)
	}
}
