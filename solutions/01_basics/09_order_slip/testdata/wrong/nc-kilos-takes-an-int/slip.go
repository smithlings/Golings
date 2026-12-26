// Wrong, must not compile: the scales in the hall send an int64.

package orderslip

import (
	"errors"
	"strconv"
	"strings"
)

// An empty pallet weighs this much.
const palletGrams = 25_000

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
	grams, err := strconv.Atoi(gramsEach)
	if err != nil {
		return "", ErrWeight
	}
	text := "ORDER SLIP\n"
	text += "item:   " + oneLine.Replace(item) + "\n"
	text += "pieces: " + strconv.Itoa(pieces) + "\n"
	text += "weight: " + kilos(pieces*grams+palletGrams) + "\n"
	return text, nil
}

// kilos writes a weight for people. The scales in the hall also use it, and they
// send an int64.
func kilos(grams int) string {
	return strconv.FormatFloat(float64(grams)/1000, 'f', 1, 64) + " kg"
}
