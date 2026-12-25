// Go has several ways to declare a name. Each one tells the reader something else:
//
//	var note string        // starts empty
//	seats := 40            // has this value now. Only inside a function
//	var wheels uint8 = 4   // has a value, but := would pick another type
//	const daysPerWeek = 7  // never changes
//
// Inside a function, each call gets new variables. Outside, all calls share one. The README
// of this chapter has the other forms, for later.
//
// TODO:
//
//  1. The slip for the first order is right, the second is not. Declare each name where it
//     belongs, in the form that fits.
//  2. Add the last line: the weight of the pieces and of the pallet they stand on. Let
//     kilos write it, and leave kilos as it is.
//  3. The office cannot tell which number of an order was wrong. Return ErrPieces or
//     ErrWeight.
//
// Done when:
//
//   - Slip("hinges", "4", "350") returns these four lines, each with a line
//     break at the end:
//
//     ORDER SLIP
//     item:   hinges
//     pieces: 4
//     weight: 26.4 kg
//
//   - A slip never depends on other orders, before it or at the same time. So no
//     variable is declared outside the functions, except oneLine and the two errors. A
//     test reads your source for that.
//
//   - Slip returns "" and ErrPieces when the pieces cannot be read, and "" and
//     ErrWeight when the weight cannot be read.
package orderslip

import (
	"errors"
	"strconv"
	"strings"
)

const (
	title       = "ORDER SLIP"
	palletGrams = 25_000 // an empty pallet
)

// Which number of an order cannot be read.
var (
	ErrPieces = errors.New("the number of pieces is not a number")
	ErrWeight = errors.New("the weight of a piece is not a number")
)

// oneLine keeps an item name on its own line.
var oneLine = strings.NewReplacer("\n", " ")

// Slip returns the text for one order: the item, how many pieces, and what one
// piece weighs in grams.
func Slip(item, count, gramsEach string) (string, error) {
	pieces, err := strconv.Atoi(count)
	if err != nil {
		return "", ErrPieces
	}
	each, err := strconv.Atoi(gramsEach)
	if err != nil {
		return "", ErrWeight
	}
	grams := int64(pieces)*int64(each) + palletGrams

	var text string
	text += title + "\n"
	text += "item:   " + oneLine.Replace(item) + "\n"
	text += "pieces: " + strconv.Itoa(pieces) + "\n"
	text += "weight: " + kilos(grams) + "\n"
	return text, nil
}

// kilos writes a weight for people. The scales in the hall also use it, and they
// send an int64.
func kilos(grams int64) string {
	return strconv.FormatFloat(float64(grams)/1000, 'f', 1, 64) + " kg"
}
