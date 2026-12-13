package logs

import (
	"maps"
	"strings"
	"testing"
)

const stream = `{"level":"info","msg":"server started"}
{"level":"warn","msg":"slow query"}
{"level":"info","msg":"request served"}
{"level":"error","msg":"upstream timeout"}
`

func TestCountLevels(t *testing.T) {
	got, err := CountLevels(strings.NewReader(stream))
	if err != nil {
		t.Fatalf("CountLevels returned %v", err)
	}
	want := map[string]int{"info": 2, "warn": 1, "error": 1}
	if !maps.Equal(got, want) {
		t.Errorf("CountLevels = %v, want %v", got, want)
	}
}

func TestCountLevelsBadLine(t *testing.T) {
	_, err := CountLevels(strings.NewReader(`{"level":"info"}` + "\n" + `{"level":`))
	if err == nil {
		t.Errorf("CountLevels accepted a truncated line; want an error")
	}
}
