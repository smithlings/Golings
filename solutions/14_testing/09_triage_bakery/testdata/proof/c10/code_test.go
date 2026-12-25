package c10

import (
	"strings"
	"testing"
)

func TestLoadPricesNamesTheLine(t *testing.T) {
	_, err := LoadPrices("rye 420\nbun eighty\nbaguette 190\n")
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("LoadPrices = %v, want an error that names line 2", err)
	}
}
