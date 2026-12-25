package c07

import "testing"

func TestWriterInsideWhileOtherHoldsTheLock(t *testing.T) {
	a := NewAlbum()
	inside, release, done := make(chan bool), make(chan bool), make(chan bool)
	go func() {
		a.Small("a.jpg", func(string) []byte {
			inside <- true
			<-release
			return nil
		})
		done <- true
	}()
	<-inside // the first visitor holds the lock now
	a.Small("b.jpg", func(string) []byte { return []byte("b") })
	if len(a.small) != 1 {
		t.Error("the second visitor did not write")
	}
	release <- true
	<-done
}
