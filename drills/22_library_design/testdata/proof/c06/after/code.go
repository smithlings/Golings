package after

import "time"

type Tide struct {
	Time   time.Time
	Moon   string // "new", "half" or "full"
	Metres float64
}
