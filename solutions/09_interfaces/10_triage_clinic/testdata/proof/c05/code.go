package c05

type Sender interface {
	Send(phone, text string) error
}

type Reminders struct {
	sender Sender
}

func NewReminders(gateway *Gateway) *Reminders {
	return &Reminders{sender: gateway}
}

func (r *Reminders) Remind(phone string) error {
	if r.sender == nil {
		return nil
	}
	return r.sender.Send(phone, "See you tomorrow!")
}

type Gateway struct{ Address string }

func (g *Gateway) Send(phone, text string) error {
	return deliver(g.Address, phone, text)
}

var sent []string

func deliver(address, phone, text string) error {
	sent = append(sent, address+" "+phone+" "+text)
	return nil
}
