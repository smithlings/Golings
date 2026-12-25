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

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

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

// The wire types have the carrier's shape. Nothing outside this file uses them. A
// pointer is nil when the key is missing or null, which "" would hide.

type wireQuote struct {
	Ref        int64  `json:"quote_ref"`
	ValidUntil string `json:"valid_until"`
	Recipient  struct {
		CountryCode string `json:"country_code"`
	} `json:"recipient"`
	Parcel struct {
		WeightG int `json:"weight_g"`
	} `json:"parcel"`
	Options []wireOption `json:"options"`
}

type wireOption struct {
	ID           int64  `json:"option_id"`
	ServiceLevel string `json:"service_level"`
	Price        struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	} `json:"price"`
	FuelSurcharge *string `json:"fuel_surcharge"`
	Delivery      struct {
		Latest *string `json:"latest"`
	} `json:"delivery"`
	PickupPoint struct {
		Name string `json:"name"`
	} `json:"pickup_point"`
}

// Parse reads the carrier's answer.
func Parse(data []byte) (Quote, error) {
	var w wireQuote
	if err := json.Unmarshal(data, &w); err != nil {
		return Quote{}, fmt.Errorf("carrier quote: %w", err)
	}
	validUntil, err := time.Parse(time.DateOnly, w.ValidUntil)
	if err != nil {
		return Quote{}, fmt.Errorf("valid_until: %w", err)
	}
	q := Quote{
		Ref:         w.Ref,
		ValidUntil:  validUntil,
		Country:     w.Recipient.CountryCode,
		WeightGrams: w.Parcel.WeightG,
	}
	for _, wo := range w.Options {
		o, err := wo.option()
		if err != nil {
			return Quote{}, fmt.Errorf("option %d: %w", wo.ID, err)
		}
		q.Options = append(q.Options, o)
	}
	return q, nil
}

func (w wireOption) option() (Option, error) {
	o := Option{
		ID:          w.ID,
		Service:     w.ServiceLevel,
		Currency:    w.Price.Currency,
		PickupPoint: w.PickupPoint.Name,
	}
	switch w.ServiceLevel {
	case "standard":
		o.Level = Standard
	case "express":
		o.Level = Express
	default:
		o.Level = Other
	}

	price, err := cents(w.Price.Amount)
	if err != nil {
		return Option{}, fmt.Errorf("price: %w", err)
	}
	o.TotalCents = price
	if w.FuelSurcharge != nil {
		surcharge, err := cents(*w.FuelSurcharge)
		if err != nil {
			return Option{}, fmt.Errorf("fuel_surcharge: %w", err)
		}
		if surcharge > math.MaxInt64-price {
			return Option{}, fmt.Errorf("price with fuel_surcharge: %d and %d cents are too much", price, surcharge)
		}
		o.TotalCents += surcharge
	}

	if w.Delivery.Latest != nil {
		o.Latest, err = time.Parse(time.DateOnly, *w.Delivery.Latest)
		if err != nil {
			return Option{}, fmt.Errorf("latest: %w", err)
		}
	}
	return o, nil
}

// cents turns "19.99" into 1999 without a float on the way.
func cents(amount string) (int64, error) {
	whole, fraction, _ := strings.Cut(amount, ".")
	if whole == "" || len(fraction) != 2 {
		return 0, fmt.Errorf("%q does not look like 19.99", amount)
	}
	n, err := strconv.ParseUint(whole+fraction, 10, 63)
	if err != nil {
		return 0, fmt.Errorf("%q does not look like 19.99: %w", amount, err)
	}
	return int64(n), nil
}
