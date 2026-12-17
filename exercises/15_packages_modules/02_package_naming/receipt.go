// I AM NOT DONE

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
// TODO:
//  1. Rename the directory utils/ to money/ and its package clause to money.
//  2. Rename FormatMoney to Format and ParseMoney to Parse.
//  3. Update the import and the calls below.
//
// Ask yourself: Does money.Format read better than money.FormatMoney, and why?
package receipt

import "github.com/smithlings/golings/exercises/15_packages_modules/02_package_naming/utils"

// Line renders one receipt line, normalising the price the customer typed.
func Line(item, price string) (string, error) {
	cents, err := utils.ParseMoney(price)
	if err != nil {
		return "", err
	}
	return item + " " + utils.FormatMoney(cents), nil
}
