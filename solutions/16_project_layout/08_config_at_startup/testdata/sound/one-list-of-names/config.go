// Sound: a small reader treats all variables alike, reads the defaults as texts, and makes one message.

package config

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// Config is everything that differs from harbour to harbour.
type Config struct {
	Gauge      string
	CheckEvery time.Duration
	WarnCM     int
}

// reader reads one variable after the other and remembers what was wrong.
type reader struct {
	lookup func(string) (string, bool)
	wrong  []string
}

// read calls parse with the text of a variable. An empty fallback means that it has to be there.
func (r *reader) read(name, fallback string, parse func(text string) bool) {
	text, ok := r.lookup(name)
	if !ok {
		text = fallback
	}
	if text == "" || !parse(text) {
		r.wrong = append(r.wrong, name)
	}
}

// Load makes a Config from the variables that lookup finds.
func Load(lookup func(name string) (value string, ok bool)) (Config, error) {
	var cfg Config
	r := &reader{lookup: lookup}
	r.read("GAUGE", "", func(text string) bool {
		cfg.Gauge = text
		return true
	})
	r.read("CHECK_EVERY", "10m", func(text string) (ok bool) {
		var err error
		cfg.CheckEvery, err = time.ParseDuration(text)
		return err == nil && cfg.CheckEvery > 0
	})
	r.read("WARN_CM", "450", func(text string) bool {
		var err error
		cfg.WarnCM, err = strconv.Atoi(text)
		return err == nil && cfg.WarnCM > 0
	})
	if len(r.wrong) > 0 {
		return cfg, errors.New("missing or wrong in the environment: " + strings.Join(r.wrong, ", "))
	}
	return cfg, nil
}

// Alarm decides when to look at the gauge, and when to wake somebody.
type Alarm struct {
	every  time.Duration
	warnCM int
	prefix string
}

// NewAlarm returns an Alarm for one harbour.
func NewAlarm(cfg Config) *Alarm {
	return &Alarm{every: cfg.CheckEvery, warnCM: cfg.WarnCM, prefix: cfg.Gauge + ": "}
}

// Next says when to look at the gauge again.
func (a *Alarm) Next(last time.Time) time.Time { return last.Add(a.every) }

// Message returns what to send to the harbour master, or "" while all is well.
func (a *Alarm) Message(cm int) string {
	if cm < a.warnCM {
		return ""
	}
	return a.prefix + strconv.Itoa(cm) + " cm"
}
