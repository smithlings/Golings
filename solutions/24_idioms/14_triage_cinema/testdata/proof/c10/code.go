package c10

type Ticket struct {
	Film  string  `json:"film"`
	Euros float64 `json:"euros"`
}

func (t Ticket) Cents() int {
	return int(t.Euros * 100)
}
