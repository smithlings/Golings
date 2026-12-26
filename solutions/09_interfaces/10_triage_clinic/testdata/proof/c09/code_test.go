package c09

import "testing"

type fakeSender struct{ sent int }

func (f *fakeSender) Send(phone, text string) error {
	f.sent++
	return nil
}

func TestTheTrainingRoomIsQuiet(t *testing.T) {
	if err := NewReminders(nil).Remind("555-0101"); err != nil {
		t.Errorf("Remind = %v", err)
	}
	var f fakeSender
	if err := NewReminders(&f).Remind("555-0101"); err != nil || f.sent != 1 {
		t.Errorf("with a sender: %v, %d sent", err, f.sent)
	}
}
