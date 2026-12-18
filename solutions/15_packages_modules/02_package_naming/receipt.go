// A package name is part of every call: callers write money.Format(...), so
// the name should say what the package provides. Two habits fight that:
//
//   - Grab-bag names (utils, common, helpers, misc) say nothing, and every
//     unrelated helper ends up in them.
//   - Stutter: inside package money, FormatMoney reads money.FormatMoney.
//
// Give the package a short, lower-case name for its job, with no
// underscores. Then drop the package name from the identifiers inside it.
//
//	strings.Builder, not strings.StringBuilder
//	http.Client, not http.HTTPClient
//
// Ask yourself: Does money.Format read better than money.FormatMoney, and why?
//
// Done when: Line still formats "espresso" at "2.50" the same way, the
// helpers live in a package money with no utils/ left, and no exported
// name inside money repeats the word money.
package receipt

import "github.com/smithlings/golings/solutions/15_packages_modules/02_package_naming/money"

// Line renders one receipt line, normalising the price the customer typed.
func Line(item, price string) (string, error) {
	cents, err := money.Parse(price)
	if err != nil {
		return "", err
	}
	return item + " " + money.Format(cents), nil
}
