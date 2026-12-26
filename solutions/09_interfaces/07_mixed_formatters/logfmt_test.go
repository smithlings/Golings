package logfmt

import (
	"encoding/json"
	"errors"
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

func TestJSONEscapes(t *testing.T) {
	want := Entry{entries[0].Time, "WARN", "path \"C:\\new\"\nnot found"}
	var sb strings.Builder
	if err := Write(&sb, JSONFormatter{}, []Entry{want}); err != nil {
		t.Fatal(err)
	}
	var got Entry
	if err := json.Unmarshal([]byte(sb.String()), &got); err != nil {
		t.Fatalf("message %q was written as\n%s\nwhich is not valid JSON: %v", want.Msg, sb.String(), err)
	}
	if got != want {
		t.Errorf("JSON for %+v reads back as %+v", want, got)
	}
	if n := strings.Count(sb.String(), "\n"); n != 1 {
		t.Errorf("message %q took %d lines, want 1", want.Msg, n)
	}
}

var errFail = errors.New("no")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errFail }

// failOn fails for one message and counts how often it is called.
type failOn struct {
	msg   string
	calls int
}

func (f *failOn) Format(e Entry) (string, error) {
	f.calls++
	if e.Msg == f.msg {
		return "", errFail
	}
	return e.Msg, nil
}

func TestWriteStopsAtFirstError(t *testing.T) {
	if err := Write(failingWriter{}, TextFormatter{}, entries); !errors.Is(err, errFail) {
		t.Errorf("Write to a writer that fails = %v, want the writer's error", err)
	}
	f := &failOn{msg: entries[0].Msg}
	if err := Write(&strings.Builder{}, f, entries); !errors.Is(err, errFail) {
		t.Errorf("Write with a formatter that fails = %v, want the formatter's error", err)
	}
	if f.calls != 1 {
		t.Errorf("the formatter failed on the first of 2 entries and was called %d times, want 1", f.calls)
	}
}
