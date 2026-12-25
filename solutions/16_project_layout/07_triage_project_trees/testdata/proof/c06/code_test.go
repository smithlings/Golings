package c06

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smithlings/golings/internal/gotool"
	"github.com/smithlings/golings/solutions/16_project_layout/07_triage_project_trees/testdata/proof/trees"
)

func TestThePathCounts(t *testing.T) {
	text, err := os.ReadFile("tree.txt")
	if err != nil {
		t.Fatal(err)
	}
	for part := range strings.SplitSeq(strings.TrimPrefix(string(text), "the repository "), "\nthe repository ") {
		name, files, _ := strings.Cut(part, "\n")
		list := filepath.Join(t.TempDir(), "list")
		files = strings.ReplaceAll("\n"+files, "\n  ", "\n")[1:]
		if err := os.WriteFile(list, []byte(files), 0o644); err != nil {
			t.Fatal(err)
		}
		trees.Check(t, list, "testdata/"+name)
	}
	if got := gotool.Run(t, "testdata/stickers", "run", "."); got != "||||||||\n" {
		t.Errorf("stickers prints %q", got)
	}
}
