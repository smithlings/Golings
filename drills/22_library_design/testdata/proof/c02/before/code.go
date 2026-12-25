package before

import "fmt"

type Tide struct {
	Hour, Minute int
	Metres       float64
}

func (t Tide) String() string {
	return fmt.Sprintf("%02d:%02d %.1f m", t.Hour, t.Minute, t.Metres)
}
