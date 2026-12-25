package osroot

import (
	"os"
	"path/filepath"
	"testing"
)

func setup(t *testing.T) (uploads string) {
	t.Helper()
	base := t.TempDir()
	uploads = filepath.Join(base, "uploads")
	if err := os.MkdirAll(filepath.Join(uploads, "avatars"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(uploads, "avatars", "ada.png"), []byte("PNG"), 0o644)
	os.WriteFile(filepath.Join(base, "secret.txt"), []byte("db password"), 0o600)
	return uploads
}

func TestReadUpload(t *testing.T) {
	uploads := setup(t)
	got, err := ReadUpload(uploads, "avatars/ada.png")
	if err != nil || string(got) != "PNG" {
		t.Errorf("ReadUpload(avatars/ada.png) = %q, %v; want \"PNG\", nil", got, err)
	}
}

func TestReadUploadTraversal(t *testing.T) {
	uploads := setup(t)
	for _, name := range []string{"../secret.txt", "avatars/../../secret.txt", filepath.Join(filepath.Dir(uploads), "secret.txt")} {
		got, err := ReadUpload(uploads, name)
		if err == nil {
			t.Errorf("ReadUpload(%q) escaped the uploads directory and read %q; want an error", name, got)
		}
	}
}

func TestReadUploadSymlink(t *testing.T) {
	uploads := setup(t)
	if err := os.Symlink("../secret.txt", filepath.Join(uploads, "link.txt")); err != nil {
		t.Skipf("cannot make a symlink here: %v", err)
	}
	if got, err := ReadUpload(uploads, "link.txt"); err == nil {
		t.Errorf("ReadUpload(link.txt) followed a symlink to ../secret.txt and read %q; want an error", got)
	}
}
