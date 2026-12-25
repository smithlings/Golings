package photos

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
	"syscall"
	"testing"
)

// Linux reports what happens in a folder, so this test also sees what is over in a moment.
func TestNothingIsWrittenUnderTheFinalName(t *testing.T) {
	f := newPhotoFolder(t)
	events, err := syscall.InotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	if err != nil {
		t.Skipf("this computer does not report changes in a folder: %v", err)
	}
	defer syscall.Close(events)
	if _, err := syscall.InotifyAddWatch(events, f.dir, syscall.IN_MODIFY); err != nil {
		t.Skipf("this computer does not report changes in a folder: %v", err)
	}
	photo := jpegPhoto(1, 9000)
	f.wantStored(f.send(formWith(photoPart{"photo", "cat.jpg", "image/jpeg", photo}).body()), "a photo", photo, ".jpg")

	buffer := make([]byte, 1<<16)
	n, _ := syscall.Read(events, buffer) // nothing to read is an error, and the best result
	for rest := buffer[:max(n, 0)]; len(rest) >= syscall.SizeofInotifyEvent; {
		length := binary.NativeEndian.Uint32(rest[12:])
		name := string(bytes.TrimRight(rest[syscall.SizeofInotifyEvent:][:length], "\x00"))
		if strings.HasSuffix(name, ".jpg") || strings.HasSuffix(name, ".png") {
			t.Fatalf("the photo was written while its name was already %s, so others could see a part of it", name)
		}
		rest = rest[syscall.SizeofInotifyEvent+length:]
	}
}

// /dev/shm is a disk in memory, and so another one than the disk with the photos.
func TestTemporaryFilesOnAnotherDisk(t *testing.T) {
	f := newPhotoFolder(t)
	other, err := os.MkdirTemp("/dev/shm", "photos-*")
	if err != nil {
		t.Skipf("this computer has no second disk for the test: %v", err)
	}
	defer os.RemoveAll(other)
	var here, there syscall.Stat_t
	if syscall.Stat(f.dir, &here) != nil || syscall.Stat(other, &there) != nil || here.Dev == there.Dev {
		t.Skip("this computer has no second disk for the test")
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, other)
	}
	f.temporary = other
	photo := jpegPhoto(1, 9000)
	f.wantStored(f.send(formWith(photoPart{"photo", "cat.jpg", "image/jpeg", photo}).body()), "a photo, with the folder for temporary files on another disk", photo, ".jpg")
}
