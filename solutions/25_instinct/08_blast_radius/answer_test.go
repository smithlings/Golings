package blastradius

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// want is the SHA-256 of the sorted answer lines joined by "\n".
const want = "61b89d3c419addacb23b3c9901a8c448d54d5732f505b10be7e3753271139b73"

func TestAnswer(t *testing.T) {
	src, err := os.ReadFile("ANSWER")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for line := range strings.Lines(string(src)) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		t.Fatal("ANSWER is empty: list the packages that must be retested when catalog changes, one per line")
	}
	if !slices.IsSorted(lines) {
		t.Error("ANSWER is not sorted")
	}
	for _, p := range lines {
		dir, ok := strings.CutPrefix(p, "example.com/shop/")
		if !ok {
			t.Errorf("%q: write full import paths, starting example.com/shop/", p)
			continue
		}
		if fi, err := os.Stat(filepath.Join("testdata", "shop", dir)); err != nil || !fi.IsDir() {
			t.Errorf("%q: no such package in testdata/shop", p)
		}
	}
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	if hex.EncodeToString(sum[:]) != want {
		t.Errorf("ANSWER lists %d packages and is not the right set. Check what imports catalog through other packages, and what imports it only in tests or only for side effects", len(lines))
	}
}
