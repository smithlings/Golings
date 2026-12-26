package parcel

import "time"

type Event interface {
	Time() time.Time
	Place() string
	isEvent()
}

// Arrived is one of the kinds of event.
type Arrived struct {
	At   time.Time
	City string
}

func (a Arrived) Time() time.Time { return a.At }
func (a Arrived) Place() string   { return a.City }
func (a Arrived) isEvent()        {}

func Track() []Event { return []Event{Arrived{City: "Leeds"}} }
