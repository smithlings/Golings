package c02

import "testing"

func TestEveryHour(t *testing.T) {
	want := "11111.................11"
	for hour := range 24 {
		if NightFare(hour) != (want[hour] == '1') {
			t.Errorf("NightFare(%d) = %v", hour, NightFare(hour))
		}
	}
}
