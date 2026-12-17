package findregression

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// The answer is stored as a hash so it is not in the repo in plain text.
const answerHash = "52b688f7f7d80ad4359083a4ed72e9f14014a3e166af2eb92f4918a4c1d601db"

// oneline matches the hash that git log --oneline puts before a subject.
var oneline = regexp.MustCompile(`^[0-9a-f]{7,64} `)

func TestAnswer(t *testing.T) {
	raw, err := os.ReadFile("ANSWER")
	if err != nil {
		t.Fatal("no ANSWER file yet: find the first bad commit and write its subject in ANSWER")
	}
	subject := oneline.ReplaceAllString(strings.TrimSpace(string(raw)), "")
	sum := sha256.Sum256([]byte(subject))
	if hex.EncodeToString(sum[:]) != answerHash {
		t.Errorf("ANSWER says %q, which is not the first commit that prints the wrong total. Check that your command marks v1.0 good, the last commit bad, and a commit that does not build as skipped (exit 125)", subject)
	}
}

func TestBundleIsIntact(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed: this exercise needs git to search the history")
	}
	cmd := exec.CommandContext(t.Context(), "git", "bundle", "list-heads", "testdata/history.bundle")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "refs/tags/v1.0") {
		t.Errorf("testdata/history.bundle is damaged (git bundle list-heads: %v):\n%s", err, out)
	}
}
