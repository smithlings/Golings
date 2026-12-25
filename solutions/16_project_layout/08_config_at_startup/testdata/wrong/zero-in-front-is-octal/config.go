// Wrong: lets ParseInt choose the base, and it reads 0450 as an octal number, 296.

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
		number, err := strconv.ParseInt(text, 0, 64)
		cm := int(number)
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
