package archive

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
)

const uploads = 25

// held stays in use until the end of the program, so that the profile can see it.
var held *Archive

var text = strings.Repeat("Today it rained again and nobody came to the market. ", 20_000) // about 1 MB

func file(i int) string {
	return fmt.Sprintf("Diary %d\nIda Lund\nrain, market\n%s", i, text)
}

func wantEntry(i int) Entry {
	return Entry{fmt.Sprint("Diary ", i), "Ida Lund", []string{"rain", "market"}, 10}
}

func TestHeldMemory(t *testing.T) {
	held = New(func(title, text string) error { return nil })
	before := inUse()
	for i := range uploads {
		if _, err := held.Upload(strings.NewReader(file(i))); err != nil {
			t.Fatalf("Upload: %v", err)
		}
	}
	after := inUse()
	if grown := (after - before) / 1e6; grown >= 2 {
		t.Errorf("after %d uploads of 1 MB the Archive holds %.0f MB, want less than 2 MB. One piece of a text is enough to hold all of it", uploads, grown)
	}
	entries := held.Entries()
	if len(entries) != uploads {
		t.Fatalf("Entries returned %d entries, want %d", len(entries), uploads)
	}
	for i, got := range entries {
		if want := wantEntry(i); !reflect.DeepEqual(got, want) {
			t.Fatalf("entry %d is %+v, want %+v", i, got, want)
		}
	}
}

// inUse returns how many bytes are still in use after a garbage collection.
func inUse() float64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.HeapAlloc)
}

func TestUpload(t *testing.T) {
	var titles, texts []string
	a := New(func(title, text string) error {
		titles, texts = append(titles, title), append(texts, text)
		return nil
	})
	got, err := a.Upload(strings.NewReader(file(7)))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}
	if want := wantEntry(7); !reflect.DeepEqual(got, want) {
		t.Errorf("Upload returned %+v, want %+v", got, want)
	}
	if len(texts) != 1 || titles[0] != "Diary 7" || texts[0] != text {
		t.Errorf("save was called %d times with the titles %q, want once, with Diary 7 and the whole text", len(texts), titles)
	}
}

func TestUploadFails(t *testing.T) {
	full := errors.New("the disk is full")
	gone := errors.New("the connection is gone")
	for _, tt := range []struct {
		what string
		r    io.Reader
		save error
		want error
	}{
		{"a file with two lines", strings.NewReader("Diary\nIda Lund\n"), nil, ErrNoHead},
		{"an empty file", strings.NewReader(""), nil, ErrNoHead},
		{"a reader that fails in the head", io.MultiReader(strings.NewReader("Diary\n"), iotest.ErrReader(gone)), nil, gone},
		{"a reader that fails in the text", io.MultiReader(strings.NewReader(file(1)), iotest.ErrReader(gone)), nil, gone},
		{"a disk that is full", strings.NewReader(file(1)), full, full},
	} {
		a := New(func(string, string) error { return tt.save })
		if _, err := a.Upload(tt.r); !errors.Is(err, tt.want) {
			t.Errorf("%s: Upload returned %v, want an error that wraps %q", tt.what, err, tt.want)
		}
		if n := len(a.Entries()); n != 0 {
			t.Errorf("%s: there are %d entries, want none", tt.what, n)
		}
	}
}
