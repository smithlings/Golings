package config

import (
	"maps"
	"strings"
	"testing"
	"time"
)

// fakeLookup returns a lookup that finds the variables in env.
func fakeLookup(env map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		value, ok := env[name]
		return value, ok
	}
}

// setOtherEnv fills the real environment with values that are valid and that no test wants.
func setOtherEnv(t *testing.T) {
	t.Setenv("GAUGE", "Elsewhere")
	t.Setenv("CHECK_EVERY", "7h")
	t.Setenv("WARN_CM", "7")
}

func TestLoad(t *testing.T) {
	setOtherEnv(t)
	for _, tt := range []struct {
		env  map[string]string
		want Config
	}{
		{
			map[string]string{"GAUGE": "Old Pier", "CHECK_EVERY": "90s", "WARN_CM": "520"},
			Config{"Old Pier", 90 * time.Second, 520},
		},
		{map[string]string{"GAUGE": "Old Pier"}, Config{"Old Pier", 10 * time.Minute, 450}},
		{map[string]string{"GAUGE": "Lock 3", "WARN_CM": "1"}, Config{"Lock 3", 10 * time.Minute, 1}},
		{map[string]string{"GAUGE": "Lock 3", "WARN_CM": "0450"}, Config{"Lock 3", 10 * time.Minute, 450}},
		{map[string]string{"GAUGE": "Lock 3", "CHECK_EVERY": "1h30m"}, Config{"Lock 3", 90 * time.Minute, 450}},
	} {
		if got, err := Load(fakeLookup(tt.env)); err != nil || got != tt.want {
			t.Errorf("Load with %v = %+v, %v, want %+v and nil", tt.env, got, err, tt.want)
		}
	}
}

func TestOneMistake(t *testing.T) {
	setOtherEnv(t)
	good := map[string]string{"GAUGE": "Old Pier", "CHECK_EVERY": "90s", "WARN_CM": "520"}
	for name, values := range map[string][]string{
		"GAUGE":       {""},
		"CHECK_EVERY": {"", "10", "ten minutes", "0s", "-5m"},
		"WARN_CM":     {"", "4.50", "4.5e2", "450cm", "0", "-450", "99999999999999999999"},
	} {
		for _, value := range values {
			env := maps.Clone(good)
			env[name] = value
			cfg, err := Load(fakeLookup(env))
			if err == nil {
				t.Errorf("Load with %s=%q = %+v and no error, want an error that names %s", name, value, cfg, name)
				continue
			}
			wantNames(t, env, err, name)
		}
	}
	noGauge := maps.Clone(good)
	delete(noGauge, "GAUGE")
	if _, err := Load(fakeLookup(noGauge)); err == nil {
		t.Error("Load without GAUGE returned no error, want one that names GAUGE")
	} else {
		wantNames(t, noGauge, err, "GAUGE")
	}
}

func TestAllMistakesAtOnce(t *testing.T) {
	setOtherEnv(t)
	for _, tt := range []struct {
		env   map[string]string
		wrong []string
	}{
		{map[string]string{"CHECK_EVERY": "10", "WARN_CM": "4.50"}, []string{"GAUGE", "CHECK_EVERY", "WARN_CM"}},
		{map[string]string{"GAUGE": "", "CHECK_EVERY": "", "WARN_CM": ""}, []string{"GAUGE", "CHECK_EVERY", "WARN_CM"}},
		{map[string]string{"GAUGE": "Old Pier", "CHECK_EVERY": "0s", "WARN_CM": "0"}, []string{"CHECK_EVERY", "WARN_CM"}},
		{map[string]string{"WARN_CM": "high"}, []string{"GAUGE", "WARN_CM"}},
	} {
		cfg, err := Load(fakeLookup(tt.env))
		if err == nil {
			t.Errorf("Load with %q = %+v and no error, want an error that names %v", tt.env, cfg, tt.wrong)
			continue
		}
		wantNames(t, tt.env, err, tt.wrong...)
	}
}

// wantNames looks for the names of the wrong variables in the error, and no others.
func wantNames(t *testing.T, env map[string]string, err error, wrong ...string) {
	t.Helper()
	isWrong := map[string]bool{}
	for _, name := range wrong {
		isWrong[name] = true
	}
	for _, name := range []string{"GAUGE", "CHECK_EVERY", "WARN_CM"} {
		switch named := strings.Contains(err.Error(), name); {
		case isWrong[name] && !named:
			t.Errorf("Load with %q: %s is wrong, and the error does not name it:\n%v", env, name, err)
		case !isWrong[name] && named:
			t.Errorf("Load with %q: %s is right, and the error names it:\n%v", env, name, err)
		}
	}
}

func TestAlarmGoesByItsConfig(t *testing.T) {
	setOtherEnv(t)
	pier := NewAlarm(Config{Gauge: "Old Pier", CheckEvery: 90 * time.Second, WarnCM: 520})
	lock := NewAlarm(Config{Gauge: "Lock 3", CheckEvery: time.Hour, WarnCM: 300})
	noon := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		alarm *Alarm
		every time.Duration
		cm    int
		want  string
	}{
		{pier, 90 * time.Second, 519, ""},
		{pier, 90 * time.Second, 520, "Old Pier: 520 cm"},
		{lock, time.Hour, 299, ""},
		{lock, time.Hour, 519, "Lock 3: 519 cm"},
	} {
		if got := tt.alarm.Message(tt.cm); got != tt.want {
			t.Errorf("Message(%d) = %q, want %q. The environment says something else than the Config here", tt.cm, got, tt.want)
		}
		if got := tt.alarm.Next(noon).Sub(noon); got != tt.every {
			t.Errorf("Next is %v after the last look, want %v. The environment says something else than the Config here", got, tt.every)
		}
	}
}
