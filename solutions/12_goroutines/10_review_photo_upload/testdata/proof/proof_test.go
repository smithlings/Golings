package proof

import (
	"errors"
	"slices"
	"testing"
	"time"

	album "github.com/smithlings/golings/solutions/12_goroutines/10_review_photo_upload/testdata/after"
)

func TestOrderOfFinishing(t *testing.T) {
	var a album.Album
	small := make(chan bool)
	links, err := a.Upload([]string{"large", "small"}, func(photo string) (string, error) {
		if photo == "small" {
			defer time.AfterFunc(50*time.Millisecond, func() { close(small) })
			return photo, nil
		}
		<-small
		return photo, nil
	})
	if err != nil || !slices.Equal(links, []string{"small", "large"}) {
		t.Errorf("Upload = %v, %v", links, err)
	}
}

func TestLockIsKept(t *testing.T) {
	var a album.Album
	if _, err := a.Upload([]string{"bad"}, func(string) (string, error) { return "", errors.New("disk full") }); err == nil {
		t.Error("no error")
	}
	done := make(chan bool)
	go func() {
		a.Upload([]string{"good"}, func(photo string) (string, error) { return photo, nil })
		close(done)
	}()
	select {
	case <-done:
		t.Error("the second upload returned")
	case <-time.After(200 * time.Millisecond):
	}
}
