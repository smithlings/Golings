// Wrong: 3 was Warn, and is now Notice.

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
	return level >= 3
}
