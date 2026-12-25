// Wrong: the text starts empty each time, but the weight is still shared by all calls.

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

var grams int64 = palletGrams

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
	grams += int64(pieces) * int64(each)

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
