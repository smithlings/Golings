// Wrong: shows the first three letters. That is a part of the secret, and tells one key from another.

package theatremail

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
)

// Secret is a text that must not be printed. Everybody who turns a value into text
// asks one of its methods.
type Secret string

const hidden = "[hidden]"

// Reveal returns the text, for the one place that needs it.
func (s Secret) Reveal() string { return string(s) }

// Format answers fmt for every verb, String a panic, and MarshalText JSON and log/slog.
func (s Secret) Format(f fmt.State, _ rune)   { io.WriteString(f, string(s[:3])+"...") }
func (s Secret) String() string               { return hidden }
func (s Secret) MarshalText() ([]byte, error) { return []byte(hidden), nil }

// Config is what the program is told at its start.
type Config struct {
	URL     string
	Workers int
	Key     Secret
}

// Load reads the settings. In main it gets os.LookupEnv and os.ReadFile.
func Load(lookup func(name string) (string, bool), readFile func(path string) ([]byte, error)) (Config, error) {
	cfg := Config{Workers: 4}
	var mistakes []error
	wrong := func(format string, args ...any) { mistakes = append(mistakes, fmt.Errorf(format, args...)) }

	url, _ := lookup("MAIL_URL")
	if cfg.URL = url; !strings.HasPrefix(url, "https://") {
		wrong("MAIL_URL has to be an address that begins with https://")
	}
	if text, ok := lookup("WORKERS"); ok {
		n, err := strconv.Atoi(text)
		if cfg.Workers = n; err != nil || n < 1 || n > 64 {
			wrong("WORKERS has to be a whole number from 1 to 64")
		}
	}
	key, inVariable := lookup("MAIL_KEY")
	path, inFile := lookup("MAIL_KEY_FILE")
	switch {
	case inVariable == inFile:
		wrong("set either MAIL_KEY or MAIL_KEY_FILE, and only one of them")
	case inVariable && key == "":
		wrong("MAIL_KEY is empty")
	case inFile:
		data, err := readFile(path)
		// Editors end a file with a line break, which is no part of the key.
		key = strings.TrimSuffix(strings.TrimSuffix(string(data), "\n"), "\r")
		if err != nil {
			wrong("MAIL_KEY_FILE names a file that cannot be read: %s", reason(err))
		} else if key == "" {
			wrong("MAIL_KEY_FILE names a file without a key")
		}
	}
	cfg.Key = Secret(key)
	if len(mistakes) > 0 {
		return Config{}, errors.Join(mistakes...)
	}
	return cfg, nil
}

// reason is the part of an error of os.ReadFile that has no path in it.
func reason(err error) string {
	if p, ok := errors.AsType[*fs.PathError](err); ok {
		return p.Err.Error()
	}
	return "unknown reason"
}
