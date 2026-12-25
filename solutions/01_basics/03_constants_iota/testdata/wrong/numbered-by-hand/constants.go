// Wrong: the numbers are right, and the next level in the middle means doing them all again.

package constants

type Level int

const (
	Unknown  Level = 0
	Debug    Level = 1
	Info     Level = 2
	Notice   Level = 3
	Warn     Level = 4
	Critical Level = 5
)

// WakesSomebody reports whether a message of this level rings the phone of
// whoever is on duty at night: a warning, or anything worse.
func WakesSomebody(level Level) bool {
	return level >= Warn
}
