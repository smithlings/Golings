// Wrong: a named bool type is still a bare true or false where it is called.

package price

import (
	"fmt"
	"strings"
)

type flag bool

// Format writes cents as euros with two decimals: "1234.50".
// A negative amount keeps its sign next to the digits: "-0.01", "EUR -0.01".
func Format(cents int, symbol, thousands flag) string {
	// Work on the magnitude as unsigned: -cents overflows for math.MinInt.
	sign, mag := "", uint64(cents)
	if cents < 0 {
		sign, mag = "-", -uint64(cents)
	}
	euros := fmt.Sprint(mag / 100)
	if thousands {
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
	if symbol {
		s = "EUR " + s
	}
	return s
}

// ReceiptLine is one line of a till receipt: the item, then the price with
// the currency and no digit grouping, so the printer's columns line up.
func ReceiptLine(item string, cents int) string {
	return item + " " + Format(cents, true, false)
}

// ReportCell is a cell in the monthly report: grouped digits, no currency.
func ReportCell(cents int) string {
	return Format(cents, false, true)
}
