// Package barcode turns the digits of an article into lines.
package barcode

import "strings"

// Lines draws one line for each digit.
func Lines(digits string) string { return strings.Repeat("|", len(digits)) }
