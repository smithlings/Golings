package quote

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func day(t time.Time) string {
	if t.IsZero() {
		return "unknown"
	}
	return t.Format("2006-01-02")
}

// lines writes a quote as text, one line for the parcel and one for each option.
func lines(q Quote) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ref %d, to %s, %d g, valid until %s\n", q.Ref, q.Country, q.WeightGrams, day(q.ValidUntil))
	levels := map[Level]string{Other: "Other", Standard: "Standard", Express: "Express"}
	for _, o := range q.Options {
		fmt.Fprintf(&b, "%d %s (%s), %d cents %s, latest %s, pickup %q\n",
			o.ID, levels[o.Level], o.Service, o.TotalCents, o.Currency, day(o.Latest), o.PickupPoint)
	}
	return b.String()
}

func check(t *testing.T, data, want string) {
	t.Helper()
	q, err := Parse([]byte(data))
	if err != nil {
		t.Fatalf("Parse returned the error %v", err)
	}
	if got := lines(q); got != want {
		t.Errorf("Parse returned\n%s\nwant\n%s", got, want)
	}
}

func TestQuoteFile(t *testing.T) {
	data, err := os.ReadFile("testdata/quote.json")
	if err != nil {
		t.Fatal(err)
	}
	check(t, string(data), `ref 9007199254740993, to SE, 1850 g, valid until 2026-03-09
9001 Standard (standard), 2028 cents EUR, latest 2026-03-07, pickup ""
9002 Express (express), 3450 cents EUR, latest 2026-03-03, pickup ""
9003 Other (night_bus), 870 cents EUR, latest unknown, pickup "Kiosk Central Station"
`)
}

// Another answer from the same carrier, with gaps in other places.
func TestOtherGaps(t *testing.T) {
	check(t, `{
	"quote_ref": 12, "valid_until": "2026-12-31",
	"recipient": {"country_code": "JP"}, "parcel": {"weight_g": 90},
	"options": [
		{"option_id": 1, "service_level": "express", "price": {"amount": "1.15", "currency": "JPY"}, "delivery": null},
		{"option_id": 2, "service_level": "", "price": {"amount": "0.00", "currency": "USD"}, "fuel_surcharge": "0.57", "pickup_point": {"id": 3, "name": null}},
		{"option_id": 3, "service_level": "standard", "price": {"amount": "1234567.89", "currency": "USD"}, "delivery": {}},
		{"option_id": 4, "service_level": "standard", "price": {"amount": "92233720368547758.06", "currency": "USD"}, "fuel_surcharge": "0.01"}
	]
}`, `ref 12, to JP, 90 g, valid until 2026-12-31
1 Express (express), 115 cents JPY, latest unknown, pickup ""
2 Other (), 57 cents USD, latest unknown, pickup ""
3 Standard (standard), 123456789 cents USD, latest unknown, pickup ""
4 Standard (standard), 9223372036854775807 cents USD, latest unknown, pickup ""
`)
	for _, options := range []string{`[]`, `null`} {
		check(t, `{"quote_ref": 13, "valid_until": "2026-01-02", "recipient": {"country_code": "NO"}, "parcel": {"weight_g": 5}, "options": `+options+"}\n",
			"ref 13, to NO, 5 g, valid until 2026-01-02\n")
	}
}

func TestBadData(t *testing.T) {
	const good = `{"option_id": 1, "service_level": "standard", "price": {"amount": "2.00", "currency": "EUR"}}`
	quote := func(until, option string) string {
		return `{"quote_ref": 1, "recipient": {"country_code": "NO"}, "parcel": {"weight_g": 5}` + until + `, "options": [` + good + `, ` + option + `]}`
	}
	// option returns a quote in which only option 712 can be wrong.
	option := func(price, rest string) string {
		return quote(`, "valid_until": "2026-01-02"`, `{"option_id": 712, "service_level": "express"`+price+rest+`}`)
	}
	const price = `, "price": {"amount": "2.00", "currency": "EUR"}`
	amount := func(text string) string {
		return option(`, "price": {"amount": `+text+`, "currency": "EUR"}`, "")
	}
	for _, tt := range []struct {
		name, data string
		names      []string // the error has to contain each of them; with a | one of two
	}{
		{"broken JSON", `{"quote_ref": 1,`, nil},
		{"a word behind the JSON", quote(`, "valid_until": "2026-01-02"`, good) + " x", nil},
		{"one brace too many", quote(`, "valid_until": "2026-01-02"`, good) + "}", nil},
		{"a second quote behind the first", quote(`, "valid_until": "2026-01-02"`, good) + "\n" + quote(`, "valid_until": "2026-01-02"`, good), nil},
		{"no valid_until", quote("", good), []string{"valid_until"}},
		{"a valid_until of null", quote(`, "valid_until": null`, good), []string{"valid_until"}},
		{"an empty valid_until", quote(`, "valid_until": ""`, good), []string{"valid_until"}},
		{"a valid_until that is no date", quote(`, "valid_until": "soon"`, good), []string{"valid_until"}},
		{"no price", option("", ""), []string{"712", "price|amount"}},
		{"a price of null", option(`, "price": null`, ""), []string{"712", "price|amount"}},
		{"an amount of null", amount(`null`), []string{"712", "price|amount"}},
		{"the amount free", amount(`"free"`), []string{"712", "price|amount"}},
		{"an empty amount", amount(`""`), []string{"712", "price|amount"}},
		{"the amount 19,99", amount(`"19,99"`), []string{"712", "price|amount"}},
		{"the amount 19", amount(`"19"`), []string{"712", "price|amount"}},
		{"the amount 19.9", amount(`"19.9"`), []string{"712", "price|amount"}},
		{"the amount 1.999", amount(`"1.999"`), []string{"712", "price|amount"}},
		{"the amount .99", amount(`".99"`), []string{"712", "price|amount"}},
		{"the amount -2.00", amount(`"-2.00"`), []string{"712", "price|amount"}},
		{"the amount NaN", amount(`"NaN"`), []string{"712", "price|amount"}},
		{"an amount of 25 digits", amount(`"99999999999999999999999.99"`), []string{"712", "price|amount"}},
		{"the amount -0.50", amount(`"-0.50"`), []string{"712", "price|amount"}},
		{"the amount +2.00", amount(`"+2.00"`), []string{"712", "price|amount"}},
		{"the amount 2.-5", amount(`"2.-5"`), []string{"712", "price|amount"}},
		{"the amount 2.+5", amount(`"2.+5"`), []string{"712", "price|amount"}},
		{"the amount  2.00", amount(`" 2.00"`), []string{"712", "price|amount"}},
		{"the amount 2.00 ", amount(`"2.00 "`), []string{"712", "price|amount"}},
		{"the amount 1_0.00", amount(`"1_0.00"`), []string{"712", "price|amount"}},
		{"the amount 922337203685477580.00", amount(`"922337203685477580.00"`), []string{"712", "price|amount"}},
		{"the surcharge -0.50", option(price, `, "fuel_surcharge": "-0.50"`), []string{"712", "fuel_surcharge"}},
		{"the surcharge +2.00", option(price, `, "fuel_surcharge": "+2.00"`), []string{"712", "fuel_surcharge"}},
		{"the surcharge 2.-5", option(price, `, "fuel_surcharge": "2.-5"`), []string{"712", "fuel_surcharge"}},
		{"the surcharge 2.+5", option(price, `, "fuel_surcharge": "2.+5"`), []string{"712", "fuel_surcharge"}},
		{"the surcharge 19", option(price, `, "fuel_surcharge": "19"`), []string{"712", "fuel_surcharge"}},
		{"the surcharge 922337203685477580.00", option(price, `, "fuel_surcharge": "922337203685477580.00"`), []string{"712", "fuel_surcharge"}},
		{"an amount that is a number", amount(`2.00`), []string{"price|amount"}},
		{"a surcharge that is a number", option(price, `, "fuel_surcharge": 0.5`), []string{"fuel_surcharge"}},
		{"a latest day that is a number", option(price, `, "delivery": {"latest": 20260302}`), []string{"latest"}},
		{"a surcharge in words", option(price, `, "fuel_surcharge": "some"`), []string{"712", "fuel_surcharge"}},
		{"an empty surcharge", option(price, `, "fuel_surcharge": ""`), []string{"712", "fuel_surcharge"}},
		{"a latest day that does not exist", option(price, `, "delivery": {"latest": "2026-02-30"}`), []string{"712", "latest"}},
		{"an empty latest day", option(price, `, "delivery": {"latest": ""}`), []string{"712", "latest"}},
		{"a sum that is one cent too large", option(`, "price": {"amount": "92233720368547758.07", "currency": "EUR"}`, `, "fuel_surcharge": "0.01"`), []string{"712", "price|fuel_surcharge"}},
		{"two amounts that are far too large together", option(`, "price": {"amount": "92233720368547758.07", "currency": "EUR"}`, `, "fuel_surcharge": "92233720368547758.07"`), []string{"712", "price|fuel_surcharge"}},
	} {
		q, err := Parse([]byte(tt.data))
		if err == nil {
			t.Errorf("%s: Parse returned no error, and\n%s", tt.name, lines(q))
			continue
		}
		for _, name := range tt.names {
			one, other, two := strings.Cut(name, "|")
			if !strings.Contains(err.Error(), one) && !(two && strings.Contains(err.Error(), other)) {
				t.Errorf("%s: the error is %q, and does not say %s", tt.name, err, strings.ReplaceAll(name, "|", " or "))
			}
		}
	}
}
