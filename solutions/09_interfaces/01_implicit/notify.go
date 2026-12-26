// An interface is a list of method signatures. Any type with those methods
// satisfies it: there is no "implements" keyword, and the type does not even
// need to know the interface exists. The signatures must match in full,
// return types included.
//
//	type Closer interface { Close() error }
//	// *os.File satisfies Closer because it has a Close() error method.
//
// To make the compiler check a type early, assign it to the interface:
//
//	var _ Closer = (*Conn)(nil)
//
// Read the compiler error: *SMSNotifier does not satisfy Notifier.
//
// Done when: the package compiles with *SMSNotifier satisfying Notifier
// (Notifier itself unchanged), NotifyAll sends one message through each
// notifier (an EmailNotifier and an SMSNotifier), and an SMS over 160
// bytes is an error.
package notify

import "fmt"

type Notifier interface {
	Notify(to, msg string) error
}

type EmailNotifier struct{ Sent []string }

func (e *EmailNotifier) Notify(to, msg string) error {
	e.Sent = append(e.Sent, fmt.Sprintf("mail %s: %s", to, msg))
	return nil
}

type SMSNotifier struct{ Sent []string }

func (s *SMSNotifier) Notify(to, msg string) error {
	if len(msg) > 160 {
		return fmt.Errorf("sms to %s: message is %d bytes, limit is 160", to, len(msg))
	}
	s.Sent = append(s.Sent, fmt.Sprintf("sms %s: %s", to, msg))
	return nil
}

func NotifyAll(notifiers []Notifier, to, msg string) error {
	for _, n := range notifiers {
		if err := n.Notify(to, msg); err != nil {
			return err
		}
	}
	return nil
}
