package notify

import (
	"strings"
	"testing"
)

var _ Notifier = (*SMSNotifier)(nil)

func TestNotifyAll(t *testing.T) {
	email, sms := &EmailNotifier{}, &SMSNotifier{}
	if err := NotifyAll([]Notifier{email, sms}, "oncall", "deploy finished"); err != nil {
		t.Fatalf("NotifyAll returned %v", err)
	}
	if len(email.Sent) != 1 || len(sms.Sent) != 1 {
		t.Errorf("sent %v and %v, want one message each", email.Sent, sms.Sent)
	}
	if err := NotifyAll([]Notifier{sms}, "oncall", strings.Repeat("x", 161)); err == nil {
		t.Errorf("a 161-byte SMS was accepted; want an error")
	}
}
