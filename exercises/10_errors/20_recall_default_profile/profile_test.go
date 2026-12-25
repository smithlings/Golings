package defaultprofile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

var wantDefault = Profile{Theme: "light", FontSize: 12}

func file(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profile.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGoodProfile(t *testing.T) {
	const data = `{"theme": "dark", "font_size": 72}`
	path := file(t, data)
	if got, err := Start(path); err != nil || got != (Profile{"dark", 72}) {
		t.Errorf("Start = %+v, %v; want the profile from the file and no error", got, err)
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != data {
		t.Errorf("after Start, the file is %q, %v; want it as it was", after, err)
	}
}

func TestDamagedProfile(t *testing.T) {
	for _, data := range []string{
		`{"theme": "dark", "font_size": 0}`,
		`{"theme": "dark", "font_size": 5}`,
		`{"theme": "dark", "font_size": 73}`,
		`{"theme": "pink", "font_size": 14}`,
		`{"theme": "dark", "font_size": "big"}`,
		`{"theme": "da`,
		``,
	} {
		path := file(t, data)
		got, err := Start(path)
		if !errors.Is(err, ErrReset) {
			t.Errorf("file %q: Start returned the error %v, want ErrReset", data, err)
		} else if err.Error() == ErrReset.Error() {
			t.Errorf("file %q: the error %q does not say what was wrong", data, err)
		}
		if got != wantDefault {
			t.Errorf("file %q: Start returned %+v, want %+v", data, got, wantDefault)
		}
		if got, err := Start(path); err != nil || got != wantDefault {
			t.Errorf("file %q: the next Start returned %+v, %v; want %+v and no error", data, got, err, wantDefault)
		}
	}
}

func TestFirstStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.json")
	for _, name := range []string{"first", "second"} {
		if got, err := Start(path); err != nil || got != wantDefault {
			t.Errorf("%s Start without a file = %+v, %v; want %+v and no error", name, got, err, wantDefault)
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("after the first Start there is no file: %v", err)
	}
}

func TestOtherErrors(t *testing.T) {
	folder := t.TempDir()
	if _, err := Start(folder); err == nil || errors.Is(err, ErrReset) {
		t.Errorf("Start with the path of a folder returned the error %v, want the one from reading it", err)
	}
	if _, err := Start(filepath.Join(folder, "missing", "profile.json")); err == nil || errors.Is(err, ErrReset) {
		t.Errorf("Start in a folder that does not exist returned the error %v, want the one from writing", err)
	}
}

// A save that fails is worse than the damage: without the error, the message comes back each time.
func TestCannotRepair(t *testing.T) {
	const damaged = `{"theme": "da`
	path := file(t, damaged)
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		f.Close()
		t.Skip("this user may write to every file")
	}
	_, err := Start(path)
	if data, _ := os.ReadFile(path); string(data) == damaged && !errors.Is(err, os.ErrPermission) {
		t.Errorf("the file is damaged, and nobody may write to it: Start returned the error %v, want the one from writing", err)
	}
}

// Not being allowed to read a file does not mean that it is damaged.
func TestCannotRead(t *testing.T) {
	const good = `{"theme": "dark", "font_size": 72}`
	path := file(t, good)
	if err := os.Chmod(path, 0o200); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(path); err == nil {
		t.Skip("this user may read every file")
	}
	if _, err := Start(path); !errors.Is(err, os.ErrPermission) || errors.Is(err, ErrReset) {
		t.Errorf("nobody may read the file: Start returned the error %v, want the one from reading", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != good {
		t.Errorf("nobody was allowed to read the file, and after Start it is %q, want it as it was", data)
	}
}
