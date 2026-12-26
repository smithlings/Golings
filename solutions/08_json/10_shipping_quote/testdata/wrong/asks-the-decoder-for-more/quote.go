// Wrong: More is made for the inside of an array: it says false when a } or ] comes next.

package quote

import (
	"bytes"
	"encoding/json"
	"errors"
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
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&w); err != nil {
		return Quote{}, fmt.Errorf("carrier quote: %w", err)
	}
	if dec.More() {
		return Quote{}, fmt.Errorf("carrier quote: %w", errors.New("more text behind the JSON"))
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
