package album

import (
	"errors"
	"slices"
	"testing"
)

func TestUpload(t *testing.T) {
	var a Album
	links, err := a.Upload([]string{"beach.jpg", "boat.jpg"}, func(photo string) (string, error) {
		return "/p/" + photo, nil
	})
	slices.Sort(links) // they finish in any order
	if want := []string{"/p/beach.jpg", "/p/boat.jpg"}; err != nil || !slices.Equal(links, want) {
		t.Errorf("Upload = %v, %v; want %v", links, err, want)
	}
	if a.Sent() != 2 {
		t.Errorf("Sent = %d, want 2", a.Sent())
	}
}

func TestUploadFails(t *testing.T) {
	var a Album
	errFull := errors.New("disk full")
	_, err := a.Upload([]string{"beach.jpg"}, func(string) (string, error) { return "", errFull })
	if !errors.Is(err, errFull) {
		t.Errorf("Upload = %v, want %v", err, errFull)
	}
}
