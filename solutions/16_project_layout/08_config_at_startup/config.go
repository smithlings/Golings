// A harbour runs this program. It reads the water level from a gauge, and when the
// water is too high it wakes the harbour master. What differs from harbour to harbour
// comes from the environment, a list of names and values that a program gets from
// whoever starts it. os.LookupEnv reads one of them:
//
//	name, ok := os.LookupEnv("HARBOUR") // ok is false when nobody has set it
//
// Every value is a text, and somebody typed it. In one harbour WARN_CM was "4.50". The
// program started without a word, and on the night of the storm it stayed silent. In
// another, the first start showed one mistake, the second start the next one, and the
// third start one more.
//
// So a program reads its environment in one place, before it does anything else, and
// makes a value of type Config from it. The rest of the program gets the Config and
// never looks at the environment. In main it looks like this:
//
//	cfg, err := Load(os.LookupEnv)
//	if err != nil {
//		log.Fatal(err) // prints the error and ends the program
//	}
//	alarm := NewAlarm(cfg)
//
// Load takes the function as a parameter, so that a test can hand it other values.
// time.ParseDuration makes a time.Duration from a text such as "90s" or "10m".
//
// Ask yourself: What did Atoi say about "4.50", and who heard it?
//
// Done when: Load asks lookup for these three variables and returns them as a Config:
//
//   - GAUGE is the name of the gauge. It has to be there.
//   - CHECK_EVERY is a duration above zero. It is 10m when nobody has set it.
//   - WARN_CM is a whole number above zero. It is 450 when nobody has set it. It is written
//     in decimal, so 0450 means 450 too, and 4.5e2 is a mistake.
//   - A variable that is set to an empty text is a mistake, for all three.
//   - If there are mistakes, Load returns one error. Its text names each variable that
//     is wrong, and none that is right.
//
// And an Alarm from NewAlarm goes by its Config, whatever the environment says.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Config is everything that differs from harbour to harbour.
type Config struct {
	Gauge      string
	CheckEvery time.Duration
	WarnCM     int
}

// Load makes a Config from the variables that lookup finds.
func Load(lookup func(name string) (value string, ok bool)) (Config, error) {
	cfg := Config{CheckEvery: 10 * time.Minute, WarnCM: 450}
	var errs []error

	if cfg.Gauge, _ = lookup("GAUGE"); cfg.Gauge == "" {
		errs = append(errs, errors.New("GAUGE is missing, want the name of a gauge"))
	}
	if text, ok := lookup("CHECK_EVERY"); ok {
		every, err := time.ParseDuration(text)
		if err != nil || every <= 0 {
			errs = append(errs, fmt.Errorf("CHECK_EVERY is %q, want a duration above zero, such as 10m", text))
		}
		cfg.CheckEvery = every
	}
	if text, ok := lookup("WARN_CM"); ok {
		cm, err := strconv.Atoi(text)
		if err != nil || cm <= 0 {
			errs = append(errs, fmt.Errorf("WARN_CM is %q, want a whole number above zero", text))
		}
		cfg.WarnCM = cm
	}
	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Alarm decides when to look at the gauge, and when to wake somebody.
type Alarm struct{ cfg Config }

// NewAlarm returns an Alarm for one harbour.
func NewAlarm(cfg Config) *Alarm {
	return &Alarm{cfg}
}

// Next says when to look at the gauge again.
func (a *Alarm) Next(last time.Time) time.Time {
	return last.Add(a.cfg.CheckEvery)
}

// Message returns what to send to the harbour master, or "" while all is well.
func (a *Alarm) Message(cm int) string {
	if cm < a.cfg.WarnCM {
		return ""
	}
	return a.cfg.Gauge + ": " + strconv.Itoa(cm) + " cm"
}
