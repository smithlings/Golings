package searchmust

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/smithlings/golings/internal/gotool"
	"os"
	"strings"
	"testing"
)

// The answer is stored as a hash so it is not in the repo in plain text. It
// was counted on Go 1.27; a later Go may add or remove a Must function.
const answerSHA256 = "e7f6c011776e8db7cd330b54174fd76f7d0216b612387a5ffcfb81e6f0919683"

func TestAnswer(t *testing.T) {
	gotool.RequireRelease(t)
	data, err := os.ReadFile("ANSWER")
	if err != nil {
		t.Fatalf("read ANSWER: %v", err)
	}
	line, _, _ := strings.Cut(string(data), "\n")
	line = strings.TrimSpace(line)
	if line == "" {
		t.Fatal("ANSWER is empty: write the count on its first line")
	}
	sum := sha256.Sum256([]byte(line))
	if hex.EncodeToString(sum[:]) != answerSHA256 {
		t.Fatalf("ANSWER says %q, which is not the Go 1.27 count. Count packages, not functions, and search every file, not just your GOOS", line)
	}
}
