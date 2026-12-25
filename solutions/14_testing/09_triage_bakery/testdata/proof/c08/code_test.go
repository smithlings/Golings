package c08

import (
	"os"
	"testing"
)

func TestLongNamesAreNotCut(t *testing.T) {
	address := os.Getenv("LABEL_PRINTER")
	if address == "" {
		t.Skip("LABEL_PRINTER is not set")
	}
	const name = "Sunflower and pumpkin seed rye"
	printed, err := PrintLabel(address, name)
	if err != nil {
		t.Fatal(err)
	}
	if printed != name {
		t.Errorf("printed %q, want %q", printed, name)
	}
}
