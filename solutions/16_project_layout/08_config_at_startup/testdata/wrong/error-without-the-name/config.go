// Wrong: joins what strconv and time say, and nobody learns which variable is meant.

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
		if err != nil {
			errs = append(errs, err)
		} else if every <= 0 {
			errs = append(errs, fmt.Errorf("%v is not above zero", every))
		}
		cfg.CheckEvery = every
	}
	if text, ok := lookup("WARN_CM"); ok {
		cm, err := strconv.Atoi(text)
		if err != nil {
			errs = append(errs, err)
		} else if cm <= 0 {
			errs = append(errs, fmt.Errorf("%d is not above zero", cm))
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
