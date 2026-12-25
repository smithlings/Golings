package invoice

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
)

// formatCents writes cents as euros with grouped digits: 123456 is
// "1,234.56".
func formatCents(cents int) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	euros := strconv.Itoa(cents / 100)
	var b strings.Builder
	// Walk the digits from the left, putting a comma before each group of
	// three counted from the right.
	first := len(euros) % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(euros[:first])
	for i := first; i < len(euros); i += 3 {
		b.WriteByte(',')
		b.WriteString(euros[i : i+3])
	}
	return fmt.Sprintf("%s%s.%02d", sign, b.String(), cents%100)
}

// parseCents reads a price in euros with up to two decimals, such as "12",
// "12.5" or "12.50", and returns cents.
func parseCents(s string) (int, error) {
	whole, frac, _ := strings.Cut(s, ".")
	if len(frac) > 2 {
		return 0, fmt.Errorf("price %q has more than two decimals", s)
	}
	euros, err := strconv.Atoi(whole)
	if err != nil {
		return 0, fmt.Errorf("price %q: %w", s, err)
	}
	cents := 0
	if frac != "" {
		frac += strings.Repeat("0", 2-len(frac))
		// ParseUint, because Atoi would take the sign in "1.-5".
		n, err := strconv.ParseUint(frac, 10, 0)
		if err != nil {
			return 0, fmt.Errorf("price %q: %w", s, err)
		}
		cents = int(n)
	}
	if strings.HasPrefix(whole, "-") {
		cents = -cents // the sign covers the decimals too, also in "-0.50"
	}
	return euros*100 + cents, nil
}

// Print writes the invoice as plain text with aligned columns.
func (inv Invoice) Print(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "Invoice %s for %s\n\n", inv.Number, inv.Customer); err != nil {
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	for _, it := range inv.Items {
		fmt.Fprintf(tw, "%s\t%d x\t%s\t%s\t\n", it.LineSKU, it.LineQty, formatCents(it.UnitPrice), formatCents(it.Amount()))
	}
	fmt.Fprintf(tw, "Subtotal\t\t\t%s\t\n", formatCents(inv.Subtotal()))
	if inv.Discount > 0 {
		fmt.Fprintf(tw, "Discount %d%%\t\t\t-%s\t\n", inv.Discount, formatCents(inv.DiscountAmount()))
	}
	fmt.Fprintf(tw, "VAT %d%%\t\t\t%s\t\n", TaxRate, formatCents(inv.Tax()))
	fmt.Fprintf(tw, "Total\t\t\t%s\t\n", formatCents(inv.Total()))
	return tw.Flush()
}
