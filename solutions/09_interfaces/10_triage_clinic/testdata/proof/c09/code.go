package c09

type Sender interface {
	Send(phone, text string) error
}

type Reminders struct {
	sender Sender
}

func NewReminders(sender Sender) *Reminders {
	return &Reminders{sender: sender}
}

func (r *Reminders) Remind(phone string) error {
	if r.sender == nil {
		return nil
	}
	return r.sender.Send(phone, "See you tomorrow!")
}
