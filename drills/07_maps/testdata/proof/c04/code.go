package c04

type Shed struct {
	Name     string
	Borrowed map[string]string // key number to member
}

func (s *Shed) Lend(key, member string) {
	s.Borrowed[key] = member
}
