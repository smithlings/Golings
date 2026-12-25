// I AM NOT DONE

// A program sends the newsletter of a museum and reads its limits from environment
// variables. MAILS_PER_MINUTE and TRIES are optional positive integers; when one is
// missing the default applies. The museum sets MAILS_PER_MINUTE=100, still only 20
// mails go out in a minute, and nothing reports an error. Reading the code did not
// make the cause obvious, and go vet does not report it either. Follow the value:
// where is it stored, and which variable does Load return?
// An idea from an earlier chapter is wrong in this code.
//
// Done when: Load returns Limits with PerMinute and Tries taken from
// MAILS_PER_MINUTE and TRIES, DefaultPerMinute and DefaultTries for missing keys,
// and an error for a value that is not a positive integer or a MAILS_PER_MINUTE
// above MaxPerMinute.
package limits

import (
	"fmt"
	"strconv"
)

const (
	DefaultPerMinute = 20
	DefaultTries     = 3
	MaxPerMinute     = 200
)

// Limits is what the program starts with.
type Limits struct {
	PerMinute int // mails
	Tries     int // for each mail
}

// intFrom reads key as a positive integer, or returns def if it is unset.
func intFrom(env map[string]string, key string, def int) (int, error) {
	raw, ok := env[key]
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s=%q: want a positive integer", key, raw)
	}
	return n, nil
}

// Load builds Limits from env.
func Load(env map[string]string) (Limits, error) {
	tries, err := intFrom(env, "TRIES", DefaultTries)
	if err != nil {
		return Limits{}, err
	}
	perMinute := DefaultPerMinute
	if perMinute, err := intFrom(env, "MAILS_PER_MINUTE", DefaultPerMinute); err != nil {
		return Limits{}, err
	} else if perMinute > MaxPerMinute {
		return Limits{}, fmt.Errorf("MAILS_PER_MINUTE=%d: more than %d", perMinute, MaxPerMinute)
	}
	return Limits{PerMinute: perMinute, Tries: tries}, nil
}
