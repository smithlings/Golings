// I AM NOT DONE

// A theatre sends its programme by mail, through a company. This program does it, on a computer that somebody
// else looks after. For the company it needs a key, and whoever has the key can send mail in the name of the theatre.
//
// Last month the key stood in the log. Nobody had written it there on purpose: the program printed its settings at the
// start, which is a good habit, and the key was one of them. This week the program ran without a word and without
// a key, because the file with the key was empty.
//
// 16_project_layout/08_config_at_startup was about reading everything once and telling all mistakes at the same time.
// That holds here too. What is new is the secret: where it comes from, and where it must not turn up. The README of the pack
// has a section "Settings and secrets" (extras/deploy/README.md).
//
// Ask yourself: In which ways can a value of type Config become text?
//
// Done when: Load makes a Config from what lookup finds, and reads files only with readFile.
//
//   - MAIL_URL has to be there, and begins with https://
//   - WORKERS is a whole number from 1 to 64, and 4 when nobody has set it.
//   - The key comes from the file that MAIL_KEY_FILE names, or from MAIL_KEY itself. If both are set, or none, that is
//     a mistake, and the error names both. One line break at the end of the file, \n or \r\n, does not belong to the
//     key. A file that cannot be read, and an empty key, are mistakes too.
//   - A variable that is set to an empty text is a mistake.
//   - If there are mistakes, Load returns one error that names every variable that is wrong, and none that is
//     right.
//   - No value of a variable is in this error, and not the path of the file either: somebody may have put the key
//     itself there by mistake.
//   - cfg.Key.Reveal() returns the key. Apart from that, nobody gets to see it or a part of it: not by printing the
//     Config or its Key with fmt, whatever the verb is (%v and %#v, but also %d and %x), not as JSON, not in a line of
//     log/slog, and not in an error of Load. Where the key would stand, there is a word that says so, such as
//     [hidden]. It is the same for every key.
package theatremail

import (
	"errors"
	"os"
	"strconv"
)

// Secret is a text that must not be printed.
type Secret string

// Reveal returns the text, for the one place that needs it.
func (s Secret) Reveal() string { return string(s) }

// Config is what the program is told at its start.
type Config struct {
	URL     string
	Workers int
	Key     Secret
}

// Load reads the settings. In main it gets os.LookupEnv and os.ReadFile.
func Load(lookup func(name string) (string, bool), readFile func(path string) ([]byte, error)) (Config, error) {
	url, _ := lookup("MAIL_URL")
	workers, err := strconv.Atoi(os.Getenv("WORKERS"))
	if err != nil {
		workers = 4
	}
	key, ok := lookup("MAIL_KEY")
	if !ok {
		path, _ := lookup("MAIL_KEY_FILE")
		data, err := readFile(path)
		if err != nil {
			return Config{}, errors.New("no key")
		}
		key = string(data)
	}
	return Config{URL: url, Workers: workers, Key: Secret(key)}, nil
}
