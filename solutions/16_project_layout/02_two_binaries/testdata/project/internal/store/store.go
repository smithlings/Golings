// Package store holds the to-do items both commands share.
package store

// Items returns the current to-do items.
func Items() []string {
	return []string{"renew passport", "book dentist"}
}
