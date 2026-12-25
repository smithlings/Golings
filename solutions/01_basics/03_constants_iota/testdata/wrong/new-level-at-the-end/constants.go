// Wrong: no number moves, and a Notice is now worse than Critical.

package constants

type Level int

const (
	Unknown Level = iota
	Debug
	Info
	Warn
	Critical
	Notice
)

// WakesSomebody reports whether a message of this level rings the phone of
// whoever is on duty at night: a warning, or anything worse.
func WakesSomebody(level Level) bool {
	return level >= Warn
}
