// Package audit records who changed what.
package audit

// Event is one change.
type Event struct{ Who, What string }
