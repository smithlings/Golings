package loyaltycard

import "testing"

func wantPoints(t *testing.T, c *Card, want int, after string) {
	t.Helper()
	if got := c.Points(); got != want {
		t.Errorf("after %s: Points() = %d, want %d", after, got, want)
	}
}

func buy(t *testing.T, c *Card, day, euros, points, want int) {
	t.Helper()
	if got := c.Buy(day, euros, points); got != want {
		t.Fatalf("Buy(%d, %d, %d) = %d, want %d", day, euros, points, got, want)
	}
}

func TestBuy(t *testing.T) {
	var c Card
	if c.Points() != 0 || c.LastVisit() != 0 {
		t.Errorf("a new card has %d points and the last visit on day %d, want 0 and 0", c.Points(), c.LastVisit())
	}
	buy(t, &c, 3, 12, 0, 1)
	wantPoints(t, &c, 12, "paying 12 euros")
	buy(t, &c, 5, 4, 10, 2)
	wantPoints(t, &c, 6, "paying 4 euros and 10 points")
	buy(t, &c, 9, 0, 6, 3)
	wantPoints(t, &c, 0, "paying with all 6 points")
	if got := c.LastVisit(); got != 9 {
		t.Errorf("LastVisit() = %d, want 9", got)
	}
}

func TestTooFewPoints(t *testing.T) {
	var c Card
	buy(t, &c, 3, 12, 0, 1)
	buy(t, &c, 7, 50, 13, 0)
	wantPoints(t, &c, 12, "a purchase that was refused")
	if got := c.LastVisit(); got != 3 {
		t.Errorf("after a purchase that was refused, LastVisit() = %d, want 3", got)
	}
	buy(t, &c, 8, 1, 0, 2)
}

func TestTwoCards(t *testing.T) {
	var ada, ben Card
	buy(t, &ada, 1, 10, 0, 1)
	buy(t, &ben, 1, 3, 0, 1)
	wantPoints(t, &ada, 10, "a purchase with another card")
}
