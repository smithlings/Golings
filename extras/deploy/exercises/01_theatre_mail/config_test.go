package theatremail

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"
	"testing"
)

const key = "k3y-9f2c-Zq"

// load calls Load with an environment and files that only the test has.
func load(env, files map[string]string) (Config, error) {
	return Load(func(name string) (string, bool) {
		value, ok := env[name]
		return value, ok
	}, func(path string) ([]byte, error) {
		if text, ok := files[path]; ok {
			return []byte(text), nil
		}
		return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
	})
}

// with returns a good environment with some changes. "-" takes a variable away.
func with(changes ...string) map[string]string {
	env := map[string]string{"MAIL_URL": "https://mail.example.com", "MAIL_KEY_FILE": "/run/secrets/mail"}
	for i := 0; i < len(changes); i += 2 {
		if changes[i+1] == "-" {
			delete(env, changes[i])
		} else {
			env[changes[i]] = changes[i+1]
		}
	}
	return env
}

func TestLoad(t *testing.T) {
	for _, tt := range []struct {
		name    string
		env     map[string]string
		file    string
		workers int
		key     string
	}{
		{"key in a file", with(), key, 4, key},
		{"a line break at the end", with(), key + "\n", 4, key},
		{"a line break of Windows", with(), key + "\r\n", 4, key},
		{"only one line break goes", with(), " a b \n\n", 4, " a b \n"},
		{"key in the variable", with("MAIL_KEY_FILE", "-", "MAIL_KEY", key), "", 4, key},
		{"one worker", with("WORKERS", "1"), key, 1, key},
		{"64 workers", with("WORKERS", "64"), key, 64, key},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := load(tt.env, map[string]string{"/run/secrets/mail": tt.file})
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.URL != "https://mail.example.com" || cfg.Workers != tt.workers || cfg.Key.Reveal() != tt.key {
				t.Errorf("Load = URL %q, Workers %d, Key %q, want https://mail.example.com, %d, %q", cfg.URL, cfg.Workers, cfg.Key.Reveal(), tt.workers, tt.key)
			}
		})
	}
}

func TestMistakes(t *testing.T) {
	all := []string{"MAIL_URL", "WORKERS", "MAIL_KEY", "MAIL_KEY_FILE"}
	for _, tt := range []struct {
		name  string
		env   map[string]string
		file  string
		wrong []string // the variables that the error has to name
	}{
		{"nothing is set", nil, key, []string{"MAIL_URL", "MAIL_KEY", "MAIL_KEY_FILE"}},
		{"no address", with("MAIL_URL", "-"), key, []string{"MAIL_URL"}},
		{"an address without https", with("MAIL_URL", "http://mail.example.com"), key, []string{"MAIL_URL"}},
		{"an empty address", with("MAIL_URL", ""), key, []string{"MAIL_URL"}},
		{"no worker", with("WORKERS", "0"), key, []string{"WORKERS"}},
		{"65 workers", with("WORKERS", "65"), key, []string{"WORKERS"}},
		{"some workers", with("WORKERS", "some"), key, []string{"WORKERS"}},
		{"empty workers", with("WORKERS", ""), key, []string{"WORKERS"}},
		{"no key", with("MAIL_KEY_FILE", "-"), key, []string{"MAIL_KEY", "MAIL_KEY_FILE"}},
		{"the key twice", with("MAIL_KEY", key), key, []string{"MAIL_KEY", "MAIL_KEY_FILE"}},
		{"an empty key", with("MAIL_KEY_FILE", "-", "MAIL_KEY", ""), key, []string{"MAIL_KEY"}},
		{"an empty name of the file", with("MAIL_KEY_FILE", ""), key, []string{"MAIL_KEY_FILE"}},
		{"an empty file", with(), "", []string{"MAIL_KEY_FILE"}},
		{"a file with one empty line", with(), "\n", []string{"MAIL_KEY_FILE"}},
		{"no such file", with("MAIL_KEY_FILE", "/run/secrets/male"), key, []string{"MAIL_KEY_FILE"}},
		{"the key in place of the path", with("MAIL_KEY_FILE", key), key, []string{"MAIL_KEY_FILE"}},
		{"the key in place of the number", with("WORKERS", key), key, []string{"WORKERS"}},
		{"a key of digits in place of the number", with("WORKERS", "9060906090"), key, []string{"WORKERS"}},
		{"another address with the key in it", with("MAIL_URL", "postgres://mail:"+key+"@db"), key, []string{"MAIL_URL"}},
		{"three at the same time", with("MAIL_URL", "mail.example.com", "WORKERS", "-3", "MAIL_KEY", key), key, all},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := load(tt.env, map[string]string{"/run/secrets/mail": tt.file})
			if err == nil {
				t.Fatalf("Load returned no error, want one that names %q", tt.wrong)
			}
			if part := partOfKey(err.Error()); part != "" {
				t.Errorf("%q of the key stands in the error: %v", part, err)
			}
			for _, name := range all {
				if got, want := names(err, name), contains(tt.wrong, name); got != want {
					t.Errorf("the error names %s: %v, want %v\n%v", name, got, want, err)
				}
			}
			for name, value := range tt.env {
				if len(value) > 4 && strings.Contains(err.Error(), value) {
					t.Errorf("the value of %s stands in the error, and it can be a key that somebody has put into the wrong place: %v", name, err)
				}
			}
		})
	}
}

// names reports whether the error has this variable. MAIL_KEY is also a part of MAIL_KEY_FILE.
func names(err error, variable string) bool {
	text := err.Error()
	if variable == "MAIL_KEY" {
		text = strings.ReplaceAll(text, "MAIL_KEY_FILE", "")
	}
	return strings.Contains(text, variable)
}

func contains(all []string, name string) bool {
	for _, n := range all {
		if n == name {
			return true
		}
	}
	return false
}

// partOfKey returns four or more characters of the key that stand in text, as they are or as hex digits.
func partOfKey(text string) string {
	for i := range len(key) - 3 {
		for _, form := range []string{"%s", "%x"} {
			if part := fmt.Sprintf(form, key[i:i+4]); strings.Contains(text, part) {
				return part
			}
		}
	}
	return ""
}

// texts returns every text that is made of a Config with this key.
func texts(t *testing.T, key string) map[string]string {
	t.Helper()
	cfg, err := load(with(), map[string]string{"/run/secrets/mail": key})
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Key.Reveal(); got != key {
		t.Fatalf("Reveal = %q, want %q", got, key)
	}
	all := map[string]string{}
	withoutTime := &slog.HandlerOptions{ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) == 0 && a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}}
	for what, v := range map[string]any{"the Config": cfg, "a pointer to it": &cfg, "the Key": cfg.Key} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d", "%x"} {
			all["fmt "+verb+" of "+what] = fmt.Sprintf(verb, v)
		}
		data, err := json.Marshal(v)
		if err != nil {
			t.Errorf("JSON of %s: %v", what, err)
		}
		all["JSON of "+what] = string(data)
		var text, js bytes.Buffer
		slog.New(slog.NewTextHandler(&text, withoutTime)).Info("start", "settings", v)
		slog.New(slog.NewJSONHandler(&js, withoutTime)).Info("start", "settings", v)
		all["a line of slog with "+what] = text.String()
		all["a line of slog as JSON with "+what] = js.String()
	}
	return all
}

func TestNobodySeesTheKey(t *testing.T) {
	first, second := texts(t, key), texts(t, "Another+key/of-22-chars")
	for where, text := range first {
		if text != second[where] {
			t.Errorf("%s tells one key from another:\n%s\n%s", where, text, second[where])
		}
	}
	if text := first["fmt %+v of the Config"]; !strings.Contains(text, "mail.example.com") {
		t.Errorf("fmt %%+v of the Config hides the other settings too:\n%s", text)
	}
	if text := first["fmt %v of the Key"]; strings.TrimSpace(text) == "" || text == "{}" {
		t.Errorf("the Key is printed as %q, and nobody can see that something is hidden there", text)
	}
}
