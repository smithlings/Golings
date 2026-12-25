//go:build stage2

// Stage 2 of 3. The shop has given away too many free coffees. Points now end after a
// year, and a purchase uses the oldest points first.
//
// Add Expire(day int). A program calls it every night. It removes the points that were
// earned 365 days before day, or earlier. Purchases keep their numbers.

package loyaltycard

import "testing"

func TestExpire(t *testing.T) {
	var c Card
	c.Expire(1)
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 100, 7, 0, 2)
	buy(t, &c, 300, 0, 2, 3)
	wantPoints(t, &c, 10, "earning 5 and 7 points and paying with 2")
	c.Expire(374)
	wantPoints(t, &c, 10, "Expire(374), when the oldest points are 364 days old")
	c.Expire(375)
	wantPoints(t, &c, 7, "Expire(375). The 2 points that were used came from the oldest 5, so 3 of those were left")
	c.Expire(375)
	wantPoints(t, &c, 7, "Expire(375) once more")
	buy(t, &c, 380, 1, 8, 0)
	buy(t, &c, 380, 1, 7, 4)
	c.Expire(465)
	wantPoints(t, &c, 1, "Expire(465)")
	if got := c.LastVisit(); got != 380 {
		t.Errorf("LastVisit() = %d, want 380", got)
	}
}

func TestOnePurchaseUsesSeveral(t *testing.T) {
	var c Card
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 20, 5, 0, 2)
	buy(t, &c, 30, 5, 0, 3)
	buy(t, &c, 40, 0, 12, 4)
	c.Expire(385)
	wantPoints(t, &c, 3, "using 12 of 15 points, and Expire for the first 10")
	c.Expire(395)
	wantPoints(t, &c, 0, "Expire for all")
}
