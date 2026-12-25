package describe

import (
	"bufio"
	"bytes"
	"testing"
)

func TestDescribe(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{"prod", `string "prod"`},
		{8080, "int 8080"},
		{int64(-9007199254740993), "int -9007199254740993"},
		{true, "bool true"},
		{[]string{"eu", "us"}, "list eu,us"},
		{nil, "null"},
		{3.5, "unsupported float64"},
	}
	for _, c := range cases {
		if got := Describe(c.in); got != c.want {
			t.Errorf("Describe(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFlush(t *testing.T) {
	var out bytes.Buffer
	buffered := bufio.NewWriter(&out)
	buffered.WriteString("saved")
	if err := Flush(buffered); err != nil || out.String() != "saved" {
		t.Errorf("Flush(bufio.Writer) left %q in the output, want %q", out.String(), "saved")
	}
	if err := Flush(&out); err != nil {
		t.Errorf("Flush(bytes.Buffer) = %v, want nil: a buffer has nothing to flush", err)
	}
}
