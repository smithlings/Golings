package c10

import "testing"

func TestAgainstExactNumbers(t *testing.T) {
	for places := 1; places <= 200; places++ {
		for taken := 0; taken <= places; taken++ {
			if NearlyFull(taken, places) != (taken*5 >= places*4) {
				t.Errorf("NearlyFull(%d, %d) = %v", taken, places, NearlyFull(taken, places))
			}
		}
	}
	if 28*100/35 != 80 || 27*100/35 != 77 || 29*100/36 != 80 {
		t.Error("the numbers in the key are wrong")
	}
}
