//go:build unix

package halfsaved

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"testing"
)

// TestDiskIsFull starts this program a second time. Then no file can have more than 10
// bytes, which a program sees in the same way as a full disk.
func init() {
	path := os.Getenv("HALF_SAVED_FULL")
	if path == "" {
		return
	}
	signal.Ignore(syscall.SIGXFSZ) // otherwise it ends the program
	limit := syscall.Rlimit{Cur: 10, Max: 10}
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		fmt.Print(err)
		os.Exit(5)
	}
	err := Save(path, func(w io.Writer) error {
		if os.Getenv("HALF_SAVED_LOOKS") == "no" {
			for line := range strings.Lines(newList) {
				io.WriteString(w, line)
			}
			return nil
		}
		_, err := io.WriteString(w, newList)
		return err
	})
	if err == nil {
		os.Exit(4)
	}
	if !errors.Is(err, syscall.EFBIG) {
		fmt.Print(err)
		os.Exit(6)
	}
	os.Exit(3)
}

func TestDiskIsFull(t *testing.T) {
	for _, tt := range []struct{ old, looks, when string }{
		{"", "yes", "the disk was full"},
		{oldList, "yes", "the disk was full"},
		{"", "no", "the disk was full, and write did not look at the errors of its writer"},
		{oldList, "no", "the disk was full, and write did not look at the errors of its writer"},
	} {
		path := newFolder(t, tt.old)
		self, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), "HALF_SAVED_FULL="+path, "HALF_SAVED_LOOKS="+tt.looks)
		out, _ := cmd.CombinedOutput()
		switch cmd.ProcessState.ExitCode() {
		case 3:
		case 4:
			t.Errorf("%s: only 10 of %d bytes went into the file, and Save returned no error", tt.when, len(newList))
		case 5:
			t.Skipf("this computer cannot limit the size of a file: %s", out)
		case 6:
			t.Errorf("%s: Save returned the error %q, which does not wrap the error of the disk", tt.when, out)
		default:
			t.Fatalf("the program with the full disk ended with %v: %s", cmd.ProcessState, out)
		}
		checkFile(t, tt.when, path, tt.old)
		checkFolder(t, tt.when, path)
	}
}
