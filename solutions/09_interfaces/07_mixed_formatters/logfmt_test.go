package logfmt

import (
	"strings"
	"testing"
	"time"
)

var entries = []Entry{
	{time.Date(2026, 3, 4, 18, 30, 0, 0, time.UTC), "INFO", "user signed in"},
	{time.Date(2026, 3, 4, 18, 31, 5, 0, time.UTC), "WARN", "slow query"},
}

func TestText(t *testing.T) {
	var sb strings.Builder
	if err := Write(&sb, TextFormatter{}, entries); err != nil {
		t.Fatal(err)
	}
	want := "2026-03-04T18:30:00Z INFO user signed in\n2026-03-04T18:31:05Z WARN slow query\n"
	if sb.String() != want {
		t.Errorf("text output:\n%s\nwant:\n%s", sb.String(), want)
	}
}

func TestJSON(t *testing.T) {
	var sb strings.Builder
	if err := Write(&sb, JSONFormatter{}, entries[:1]); err != nil {
		t.Fatal(err)
	}
	want := `{"time":"2026-03-04T18:30:00Z","level":"INFO","msg":"user signed in"}` + "\n"
	if sb.String() != want {
		t.Errorf("json output:\n%s\nwant:\n%s", sb.String(), want)
	}
}
