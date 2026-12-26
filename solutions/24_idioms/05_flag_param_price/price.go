// A bool parameter hides its meaning at the call site. Format(c, true, false)
// does not say which true is which, and two bools swap without a compile
// error. Go code either splits the function in two, so the name says it, or
// passes a small struct whose field names show up where it is called. The
// standard library does the second in image/jpeg:
//
//	jpeg.Encode(w, img, &jpeg.Options{Quality: 90})
//
// A zero struct is the default, so callers name only what they change.
//
// Done when: ReceiptLine and ReportCell match their doc comments for every
// amount in the test table, negative ones included, and no function in
// price.go takes a bool parameter, or one of a type declared as bool, which
// still accepts a bare true.
package price

import (
	"fmt"
	"strings"
)

// Style says how Format writes an amount.
type Style struct {
	Symbol    bool // put "EUR " in front
	Thousands bool // group digits: "1,234.50"
}

// Format writes cents as euros with two decimals: "1234.50", styled by st.
// A negative amount keeps its sign next to the digits: "-0.01", "EUR -0.01".
func Format(cents int, st Style) string {
	// Work on the magnitude as unsigned: -cents overflows for math.MinInt.
	sign, mag := "", uint64(cents)
	if cents < 0 {
		sign, mag = "-", -uint64(cents)
	}
	euros := fmt.Sprint(mag / 100)
	if st.Thousands {
		var b strings.Builder
		for i, d := range euros {
			if i > 0 && (len(euros)-i)%3 == 0 {
				b.WriteByte(',')
			}
			b.WriteRune(d)
		}
		euros = b.String()
	}
	s := fmt.Sprintf("%s%s.%02d", sign, euros, mag%100)
	if st.Symbol {
		s = "EUR " + s
	}
	return s
}

// ReceiptLine is one line of a till receipt: the item, then the price with
// the currency and no digit grouping, so the printer's columns line up.
func ReceiptLine(item string, cents int) string {
	return item + " " + Format(cents, Style{Symbol: true})
}

// ReportCell is a cell in the monthly report: grouped digits, no currency.
func ReportCell(cents int) string {
	return Format(cents, Style{Thousands: true})
}
