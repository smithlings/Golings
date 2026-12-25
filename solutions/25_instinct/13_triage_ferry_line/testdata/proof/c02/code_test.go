//go:build unix

package c02

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestMoreSlipsThanOpenFiles(t *testing.T) {
	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &before); err != nil {
		t.Fatal(err)
	}
	low := before
	low.Cur = 64
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &low); err != nil {
		t.Fatal(err)
	}
	defer syscall.Setrlimit(syscall.RLIMIT_NOFILE, &before)
	slip := filepath.Join(t.TempDir(), "slip.txt")
	if err := os.WriteFile(slip, []byte("7500\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	slips := make([]string, 1000)
	for i := range slips {
		slips[i] = slip
	}
	if got, err := TotalWeight(slips); got != 7_500_000 || err != nil {
		t.Errorf("got %d, %v", got, err)
	}
	if err := os.WriteFile(slip, []byte("heavy"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := TotalWeight(slips); err == nil {
		t.Error("a slip without a number gave no error")
	}
	if _, err := TotalWeight([]string{slip + ".gone"}); err == nil {
		t.Error("a missing slip gave no error")
	}
}
