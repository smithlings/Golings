package importer

import (
	"bytes"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"testing"
)

func TestImportAddsLineNumber(t *testing.T) {
	var logs bytes.Buffer
	im := &Importer{Log: slog.New(slog.NewTextHandler(&logs, nil))}
	_, err := im.Import([]string{"A-1,3", "B-2,three"})
	if err == nil {
		t.Fatal("Import returned no error for a bad quantity")
	}
	if !strings.HasPrefix(err.Error(), "line 2: sku B-2: ") {
		t.Errorf("error = %q, want it to start with %q", err, "line 2: sku B-2: ")
	}
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("errors.Is(err, strconv.ErrSyntax) = false, want true: the strconv cause is lost")
	}
	if logs.Len() != 0 {
		t.Errorf("Import logged, but it returns the error, so the caller handles it:\n%s", logs.String())
	}
}

func TestRunLogsOnce(t *testing.T) {
	var logs bytes.Buffer
	im := &Importer{Log: slog.New(slog.NewTextHandler(&logs, nil))}
	if code := im.Run([]string{"A-1,3", "B-2,three"}); code != 1 {
		t.Errorf("Run exit code = %d, want 1", code)
	}
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("one failure was logged %d times, want once:\n%s", len(lines), logs.String())
	}
	if !strings.Contains(lines[0], "line 2") {
		t.Errorf("the single log line should carry the full context, got:\n%s", lines[0])
	}
}
