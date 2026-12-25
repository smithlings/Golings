// I AM NOT DONE

// A web shop asks a carrier what a parcel would cost. testdata/quote.json is a real
// answer. It has the shape that suits the carrier, not the shop: nested objects,
// money and dates as text, keys that are missing or null, and more than the shop
// needs.
//
// The rest of the shop should see none of that. It works with Quote and Option,
// which are finished below. Between the two you need types that mirror the JSON, and
// a step that turns one into the other. That step is also the one place where bad
// data can be stopped.
//
// What the carrier promises:
//
//   - An amount is text: digits, a point and two more digits, such as "19.99". A
//     price is always there. fuel_surcharge comes on top, and is missing or null when
//     there is none.
//   - A date is text such as "2026-03-09", and time.Parse(time.DateOnly, text) reads
//     it. valid_until is always there. delivery.latest is missing or null when the
//     carrier cannot say.
//   - New service levels come without a warning. Customers may still choose them.
//
// Done when:
//
//   - Parse turns testdata/quote.json into the right Quote, to the cent.
//   - The service levels standard and express become the Level Standard and Express.
//     An Option with any other service level has the Level Other. For each option,
//     Service is the carrier's own word.
//   - A Latest or a PickupPoint that is missing or null is the zero value. A quote
//     without options is not an error.
//   - Parse returns an error when the JSON is broken, when the price or valid_until is
//     missing or null, and when an amount or a date does not look as promised. The
//     empty text "" is neither an amount nor a date, so it is an error too. JSON with
//     anything but white space behind it is broken. TotalCents never overflows: a sum
//     above math.MaxInt64, the largest int64, is an error.
//   - Except for broken JSON, the error has the carrier's key in it, such as
//     valid_until, fuel_surcharge, latest, and price or amount. For an option it also
//     has the id. Only when a value has another JSON type, such as the number 2.00 where
//     text was promised, the key is enough.
package quote

import "time"

type Level int

const (
	Other Level = iota
	Standard
	Express
)

// Quote is an offer for one parcel.
type Quote struct {
	Ref         int64
	ValidUntil  time.Time
	Country     string // where the parcel goes, such as "SE"
	WeightGrams int
	Options     []Option
}

// Option is one way to send the parcel.
type Option struct {
	ID          int64
	Level       Level
	Service     string
	TotalCents  int64 // the price with the surcharge
	Currency    string
	Latest      time.Time
	PickupPoint string // the name of the place
}

// Parse reads the carrier's answer.
func Parse(data []byte) (Quote, error) {
	return Quote{}, nil
}
