// Wrong: 4 is Warn today, and the next level in the middle breaks it again.

package constants

type Level int

const (
	Unknown Level = iota
	Debug
	Info
	Notice
	Warn
	Critical
)

// WakesSomebody reports whether a message of this level rings the phone of
// whoever is on duty at night: a warning, or anything worse.
func WakesSomebody(level Level) bool {
	return level >= 4
}
