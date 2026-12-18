package preview

import (
	"bytes"
	"testing"
	"unicode/utf8"
)

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := NewCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestPreview(t *testing.T) {
	tests := []struct {
		name  string
		width string
		text  string
		want  string
	}{
		{"fits", "20", "Release notes", "Release notes\n"},
		{"exact", "5", "hello", "hello\n"},
		{"cut ascii", "5", "hello world", "hello...\n"},
		{"accents", "4", "Cr\u00e8me br\u00fbl\u00e9e", "Cr\u00e8m...\n"},
		{"accents fit", "12", "Cr\u00e8me br\u00fbl\u00e9e", "Cr\u00e8me br\u00fbl\u00e9e\n"},
		{"japanese", "3", "\u65e5\u672c\u8a9e\u306e\u30bf\u30a4\u30c8\u30eb", "\u65e5\u672c\u8a9e...\n"},
		{"emoji", "2", "\U0001F600\U0001F680\U0001F4A1", "\U0001F600\U0001F680...\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := run(t, "--width", tt.width, tt.text)
			if err != nil {
				t.Fatal(err)
			}
			if !utf8.ValidString(out) {
				t.Errorf("output %q is not valid UTF-8", out)
			}
			if out != tt.want {
				t.Errorf("preview --width %s %q = %q, want %q", tt.width, tt.text, out, tt.want)
			}
		})
	}
}

func TestBadWidth(t *testing.T) {
	for _, w := range []string{"0", "-3"} {
		if out, err := run(t, "--width", w, "hello"); err == nil {
			t.Errorf("--width %s returned no error, output %q", w, out)
		}
	}
}
