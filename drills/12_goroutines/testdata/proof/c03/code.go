package c03

type Alarm interface{ Ring() }

type Panel struct {
	alarms []Alarm
}

func NewPanel(lamp *Lamp, siren *Siren) *Panel {
	return &Panel{alarms: []Alarm{lamp, siren}}
}

func (p *Panel) Emergency() {
	for _, a := range p.alarms {
		if a != nil {
			a.Ring()
		}
	}
}

type Lamp struct{ On bool }

func (l *Lamp) Ring() { l.On = true }

type Siren struct{ Volume int }

func (s *Siren) Ring() { s.Volume = 100 }
