// I AM NOT DONE

// A mail client shows each sender as a small avatar badge made of their
// initials. Sender implements fmt.Stringer, so anything that prints a
// Sender, whether through fmt, a log line or a template, gets the badge
// text: the first letter of every word in the name.
//
// Something learned in an earlier chapter is wrong in this code, so some
// senders get a garbled badge.
//
// Done when: Sender's String method returns the first letter of each
// space-separated word of Name, for any alphabet, and an empty string for
// an empty name.
package initials

import "fmt"

// Sender is the author of a message.
type Sender struct {
	Name string
}

var _ fmt.Stringer = Sender{}

// String returns the badge text for the sender.
func (s Sender) String() string {
	var badge string
	for i := 0; i < len(s.Name); i++ {
		if i == 0 || s.Name[i-1] == ' ' {
			badge += string(s.Name[i])
		}
	}
	return badge
}
