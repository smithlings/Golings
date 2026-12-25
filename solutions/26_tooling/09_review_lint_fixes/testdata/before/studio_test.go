package studio

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"slices"
	"testing"
)

func TestPhotoSize(t *testing.T) {
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, image.NewGray(image.Rect(0, 0, 40, 30)), nil); err != nil {
		t.Fatal(err)
	}
	if w, h, err := PhotoSize(&photo); w != 40 || h != 30 || err != nil {
		t.Errorf("PhotoSize = %d, %d, %v, want 40, 30", w, h, err)
	}
}

func TestHandOut(t *testing.T) {
	if err := HandOut(Pot{"blue bowl", true, true}); err != nil {
		t.Errorf("a pot that is paid and cool: %v", err)
	}
	if err := HandOut(Pot{"blue bowl", false, false}); !errors.Is(err, ErrNotReady) {
		t.Errorf("a pot that is neither paid nor cool: %v, want ErrNotReady", err)
	}
}

// shelf is a Store in memory.
type shelf map[string]*bytes.Buffer

type file struct{ *bytes.Buffer }

func (file) Close() error { return nil }

func (s shelf) Create(name string) (io.WriteCloser, error) {
	s[name] = new(bytes.Buffer)
	return file{s[name]}, nil
}

func (s shelf) Open(name string) (io.ReadCloser, error) {
	if s[name] == nil {
		return nil, ErrNoFile
	}
	return file{s[name]}, nil
}

func TestNames(t *testing.T) {
	store := shelf{}
	if got, err := LoadNames(store); len(got) != 0 || err != nil {
		t.Errorf("before the first SaveNames: %q, %v, want none", got, err)
	}
	want := []string{"blue bowl", "tall jug"}
	if err := SaveNames(store, want); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadNames(store); !slices.Equal(got, want) || err != nil {
		t.Errorf("LoadNames = %q, %v, want %q", got, err, want)
	}
}
