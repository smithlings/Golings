package halfsaved

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	oldList = "Ada\nBo\nCem\n"
	newList = "Ada\nBo\nCem\nDora\nEmil\n"
)

func TestMain(m *testing.M) {
	// TestProgramDies starts this program a second time, to stop it during a Save.
	if path := os.Getenv("HALF_SAVED_DIE"); path != "" {
		Save(path, func(w io.Writer) error {
			io.WriteString(w, "Ada\nB")
			os.Exit(3)
			return nil
		})
		os.Exit(4)
	}
	os.Exit(m.Run())
}

// newFolder returns the path of a list in a folder of its own. Without a text there is no
// file yet. The folder for temporary files is out of reach, as if it were on another disk.
func newFolder(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "members.txt")
	if text != "" {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, filepath.Join(filepath.Dir(path), "on-another-disk"))
	}
	return path
}

func writeText(text string) func(io.Writer) error {
	return func(w io.Writer) error {
		_, err := io.WriteString(w, text)
		return err
	}
}

func checkFile(t *testing.T, when, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if want == "" && errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		t.Errorf("%s: %v, want a file with %q", when, err, want)
	} else if want == "" {
		t.Errorf("%s: there is a file with %q, want none until it is complete", when, got)
	} else if string(got) != want {
		t.Errorf("%s: the file has %q, want %q", when, got, want)
	}
}

// checkFolder checks that the folder of path has no other files.
func checkFolder(t *testing.T, when, path string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != filepath.Base(path) {
			t.Errorf("%s: %s is left in the folder", when, e.Name())
		}
	}
}

func TestSave(t *testing.T) {
	for _, old := range []string{"", oldList} {
		path := newFolder(t, old)
		err := Save(path, func(w io.Writer) error {
			io.WriteString(w, newList[:9])
			checkFile(t, "in the middle of Save", path, old)
			_, err := io.WriteString(w, newList[9:])
			checkFile(t, "at the end of write", path, old)
			return err
		})
		if err != nil {
			t.Errorf("Save: %v", err)
		}
		checkFile(t, "after Save", path, newList)
		checkFolder(t, "after Save", path)
	}
}

func TestPathWithoutFolder(t *testing.T) {
	path := newFolder(t, oldList)
	t.Chdir(filepath.Dir(path))
	if err := Save("members.txt", writeText(newList)); err != nil {
		t.Errorf("Save(%q): %v", "members.txt", err)
	}
	checkFile(t, "after Save", path, newList)
	checkFolder(t, "after Save", path)
}

func TestWriteFails(t *testing.T) {
	broken := errors.New("the list has a member without a name")
	for _, old := range []string{"", oldList} {
		for n := range len(newList) + 1 {
			path := newFolder(t, old)
			err := Save(path, func(w io.Writer) error {
				io.WriteString(w, newList[:n])
				return broken
			})
			if !errors.Is(err, broken) {
				t.Fatalf("write failed after %d bytes, and Save returned %v, want the error of write", n, err)
			}
			checkFile(t, "after write failed", path, old)
			checkFolder(t, "after write failed", path)
			if t.Failed() {
				return
			}
		}
	}
}

func TestWritePanics(t *testing.T) {
	path := newFolder(t, oldList)
	func() {
		defer func() {
			if p := recover(); p != "no name" {
				t.Errorf("write panicked with %q, and the caller of Save got %v", "no name", p)
			}
		}()
		Save(path, func(w io.Writer) error {
			io.WriteString(w, "Ada\nB")
			panic("no name")
		})
	}()
	checkFile(t, "after write panicked", path, oldList)
	checkFolder(t, "after write panicked", path)
}

// Here all goes well until the end: a folder is in the place of the file.
func TestLastStepFails(t *testing.T) {
	path := newFolder(t, "")
	if err := os.MkdirAll(filepath.Join(path, "photos"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, writeText(newList)); err == nil {
		t.Error("path is a folder, and Save returned no error")
	}
	checkFolder(t, "path is a folder, and Save failed", path)
	if _, err := os.Stat(filepath.Join(path, "photos")); err != nil {
		t.Errorf("path was a folder, and Save has changed it: %v", err)
	}
}

func TestReaderHasTheOldFileOpen(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows can refuse the last step while the file is open")
	}
	path := newFolder(t, oldList)
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	start := make([]byte, 4)
	if _, err := io.ReadFull(reader, start); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, writeText(newList)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	rest, err := io.ReadAll(reader)
	if got := string(start) + string(rest); err != nil || got != oldList {
		t.Errorf("somebody opened the old file, and Save ran while he was reading: he got %q, %v, want %q", got, err, oldList)
	}
}

// This also runs on Windows, where the test above cannot.
func TestSaveMakesANewFile(t *testing.T) {
	path := newFolder(t, oldList)
	before := openInfo(t, path)
	if err := Save(path, writeText(newList)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if os.SameFile(before, openInfo(t, path)) {
		t.Error("Save wrote into the old file, so somebody who has it open does not get the old version to its end")
	}
}

// openInfo describes the file that is at path now. On Windows os.Stat looks later which file it is.
func openInfo(t *testing.T, path string) fs.FileInfo {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestReadersDuringManySaves(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows can refuse the last step while the file is open")
	}
	path := newFolder(t, oldList)
	before := permissions(t, path)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != oldList && string(got) != newList {
				t.Errorf("during a Save somebody read %q, %v, want the old version or the new one", got, err)
				return
			}
			if info, err := os.Stat(path); err == nil && info.Mode().Perm() != before {
				t.Errorf("during a Save the file had the permissions %04o, want %04o at every moment", info.Mode().Perm(), before)
				return
			}
		}
	}()
	for start := time.Now(); time.Since(start) < 500*time.Millisecond; {
		for _, text := range []string{newList, oldList} {
			if err := Save(path, writeText(text)); err != nil {
				t.Errorf("Save: %v", err)
			}
		}
	}
	close(stop)
	<-done
}

// The second Save begins and ends while the first is in the middle of write.
func TestTwoSaves(t *testing.T) {
	path := newFolder(t, oldList)
	first := strings.Repeat("first\n", 20_000)
	second := strings.Repeat("the second is longer\n", 20_000)
	err := Save(path, func(w io.Writer) error {
		io.WriteString(w, first[:len(first)/2])
		done := make(chan error, 1)
		go func() { done <- Save(path, writeText(second)) }()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("a second Save during the first: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Error("a second Save waits for the first, and two programs could not do that")
		}
		_, err := io.WriteString(w, first[len(first)/2:])
		return err
	})
	if err != nil {
		t.Errorf("the first Save, with a second one in the middle: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte(first)) && !bytes.Equal(got, []byte(second)) {
		t.Errorf("after two Saves at the same time the file has %d bytes that are neither of the two versions", len(got))
	}
	checkFolder(t, "after two Saves", path)
}

func TestProgramDies(t *testing.T) {
	path := newFolder(t, oldList)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), "HALF_SAVED_DIE="+path)
		cmd.Run()
		if code := cmd.ProcessState.ExitCode(); code != 3 {
			t.Fatalf("the program should have died while Save called write, and it ended with %d", code)
		}
		checkFile(t, "the program died during write", path, oldList)
	}
	if err := Save(path, writeText(newList)); err != nil {
		t.Errorf("Save, after the program died during an earlier one: %v", err)
	}
	checkFile(t, "after the next Save", path, newList)
}

func TestPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has other permissions")
	}
	for _, want := range []fs.FileMode{0o600, 0o640, 0o664} {
		path := newFolder(t, oldList)
		if err := os.Chmod(path, want); err != nil {
			t.Fatal(err)
		}
		if err := Save(path, writeText(newList)); err != nil {
			t.Fatalf("Save: %v", err)
		}
		if got := permissions(t, path); got != want {
			t.Errorf("the old file had the permissions %04o, and the new one has %04o", want, got)
		}
	}
	path := newFolder(t, "")
	if err := Save(path, writeText(newList)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	// Some computers take permissions away from every new file.
	usual := filepath.Join(t.TempDir(), "usual")
	if err := os.WriteFile(usual, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := permissions(t, path); got != 0o644 && got != permissions(t, usual) {
		t.Errorf("a new file has the permissions %04o, want 0644", got)
	}
}

func TestPrivateFileStaysPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has other permissions")
	}
	path := newFolder(t, oldList)
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	Save(path, func(w io.Writer) error {
		_, err := io.WriteString(w, newList)
		entries, _ := os.ReadDir(filepath.Dir(path))
		for _, e := range entries {
			if got := permissions(t, filepath.Join(filepath.Dir(path), e.Name())); got&0o077 != 0 {
				t.Errorf("the list has the permissions 0600, and during write %s has %04o, so others can read the new version", e.Name(), got)
			}
		}
		return err
	})
}

func permissions(t *testing.T, path string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}
