// Sound: one struct without names inside for the whole answer, and a check of the digits before they are read.

package quote

import (
	"encoding/json"
	"errors"
	"fmt"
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

func date(s string) (time.Time, error) { return time.Parse("2006-01-02", s) }

func Parse(data []byte) (Quote, error) {
	var in struct {
		Ref   int64   `json:"quote_ref"`
		Until *string `json:"valid_until"`
		To    struct {
			Country string `json:"country_code"`
		} `json:"recipient"`
		Parcel struct {
			W int `json:"weight_g"`
		} `json:"parcel"`
		Options []struct {
			ID    int64  `json:"option_id"`
			Level string `json:"service_level"`
			Price struct {
				Amount   string `json:"amount"`
				Currency string `json:"currency"`
			} `json:"price"`
			Fuel     *string `json:"fuel_surcharge"`
			Delivery struct {
				Latest *string `json:"latest"`
			} `json:"delivery"`
			Pickup struct {
				Name string `json:"name"`
			} `json:"pickup_point"`
		} `json:"options"`
	}
	if err := json.Unmarshal(data, &in); err != nil {
		return Quote{}, err
	}
	if in.Until == nil {
		return Quote{}, errors.New("valid_until is missing")
	}
	until, err := date(*in.Until)
	if err != nil {
		return Quote{}, fmt.Errorf("valid_until: %w", err)
	}
	out := Quote{Ref: in.Ref, ValidUntil: until, Country: in.To.Country, WeightGrams: in.Parcel.W}
	for _, o := range in.Options {
		c, err := cents(o.Price.Amount)
		if err != nil {
			return Quote{}, fmt.Errorf("option %d: price: %w", o.ID, err)
		}
		if o.Fuel != nil {
			f, err := cents(*o.Fuel)
			if err != nil {
				return Quote{}, fmt.Errorf("option %d: fuel_surcharge: %w", o.ID, err)
			}
			if c += f; c < 0 { // two amounts of 0 or more, so only an overflow gets here
				return Quote{}, fmt.Errorf("option %d: price and fuel_surcharge are too large", o.ID)
			}
		}
		opt := Option{ID: o.ID, Service: o.Level, TotalCents: c, Currency: o.Price.Currency, PickupPoint: o.Pickup.Name}
		opt.Level = map[string]Level{"standard": Standard, "express": Express}[o.Level]
		if o.Delivery.Latest != nil {
			if opt.Latest, err = date(*o.Delivery.Latest); err != nil {
				return Quote{}, fmt.Errorf("option %d: latest: %w", o.ID, err)
			}
		}
		out.Options = append(out.Options, opt)
	}
	return out, nil
}

func cents(s string) (int64, error) {
	whole, part, ok := strings.Cut(s, ".")
	digits := whole + part
	if !ok || whole == "" || len(part) != 2 || strings.Trim(digits, "0123456789") != "" {
		return 0, fmt.Errorf("%q is not an amount", s)
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil {
		return 0, err
	}
	return n, nil
}
