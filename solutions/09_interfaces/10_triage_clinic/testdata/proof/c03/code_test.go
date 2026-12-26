package c03

import (
	"slices"
	"strings"
	"testing"
)

func TestLosesTheRestWithoutAnError(t *testing.T) {
	short := "Ana\tcough\nTom\tknee\nIda\tcheckup\n"
	if got, err := ReadNames(strings.NewReader(short)); err != nil || !slices.Equal(got, []string{"Ana", "Tom", "Ida"}) {
		t.Errorf("short notes: %v, %v", got, err)
	}
	long := "Ana\tcough\nTom\t" + strings.Repeat("knee again, ", 6000) + "\nIda\tcheckup\n"
	if got, err := ReadNames(strings.NewReader(long)); err != nil || !slices.Equal(got, []string{"Ana"}) {
		t.Errorf("long notes: %v, %v, want only Ana and no error", got, err)
	}
}
