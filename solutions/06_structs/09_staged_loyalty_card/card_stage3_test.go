//go:build stage3

// Stage 3 of 3. Sometimes the coffee is cold and a customer wants to give a purchase back.
// Many people rebuild their design here, and that is no sign that the first two stages went wrong.
// This is the hardest piece of the chapter, and its hints go further than usual.
//
// Add Cancel(number int) bool. It takes back the purchase with that number:
//
//   - The points that the purchase earned go away. If a later purchase has used some of
//     them, Cancel returns false and changes nothing. Points that have expired unused are no
//     reason to refuse.
//   - The points that it used come back. They are as old as they were before. What has
//     expired by then stays expired.
//   - For a number that does not exist, or a purchase that is cancelled already, Cancel
//     returns false and changes nothing.
//
// LastVisit and the numbers of the other purchases stay as they are.
//
// An example: purchase 1 earns 5 points and purchase 2 earns 7. Purchase 3 uses 8, the 5 of
// purchase 1 and 3 of purchase 2. Now Cancel(1) and Cancel(2) return false. After Cancel(3)
// there are 12 points again, 5 as old as purchase 1 and 7 as old as purchase 2. Then both of
// these can be cancelled too.

package loyaltycard

import "testing"

func cancel(t *testing.T, c *Card, number int, want bool) {
	t.Helper()
	if got := c.Cancel(number); got != want {
		t.Fatalf("Cancel(%d) = %v, want %v", number, got, want)
	}
}

func TestCancel(t *testing.T) {
	var c Card
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 100, 7, 0, 2)
	buy(t, &c, 200, 20, 8, 3)
	wantPoints(t, &c, 24, "earning 5, 7 and 20 points and paying with 8")
	cancel(t, &c, 1, false)
	cancel(t, &c, 2, false)
	wantPoints(t, &c, 24, "two calls of Cancel that were refused")
	cancel(t, &c, 3, true)
	wantPoints(t, &c, 12, "taking back the purchase that earned 20 points and used 8")
	if got := c.LastVisit(); got != 200 {
		t.Errorf("after Cancel, LastVisit() = %d, want 200", got)
	}
	c.Expire(375)
	wantPoints(t, &c, 7, "Expire(375). The points that came back are as old as before, so 5 of them end")
	buy(t, &c, 376, 1, 0, 4)
	cancel(t, &c, 2, true)
	wantPoints(t, &c, 1, "taking back purchase 2, whose points nobody uses any more")
}

func TestCancelAfterExpire(t *testing.T) {
	var c Card
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 100, 7, 0, 2)
	buy(t, &c, 200, 0, 6, 3)
	c.Expire(375)
	wantPoints(t, &c, 6, "using 6 of 12 points, and Expire(375)")
	cancel(t, &c, 3, true)
	wantPoints(t, &c, 7, "taking back a purchase that used 5 old points and 1 newer one. The old ones have expired")
}

// Purchase 2 used points of 1, and 3 used points of both.
func TestRefusedCancelGivesNothingBack(t *testing.T) {
	var c Card
	buy(t, &c, 10, 10, 0, 1)
	buy(t, &c, 20, 20, 4, 2)
	buy(t, &c, 30, 0, 10, 3)
	cancel(t, &c, 2, false)
	wantPoints(t, &c, 16, "a Cancel for purchase 2 that was refused")
	cancel(t, &c, 3, true)
	wantPoints(t, &c, 26, "taking back purchase 3, which used 10")
	cancel(t, &c, 2, true)
	wantPoints(t, &c, 10, "taking back purchase 2 as well, which earned 20 and used 4")
}

func TestOldestFirstAfterCancel(t *testing.T) {
	var c Card
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 100, 7, 0, 2)
	buy(t, &c, 200, 0, 5, 3)
	cancel(t, &c, 3, true)
	buy(t, &c, 300, 0, 5, 4)
	c.Expire(375)
	wantPoints(t, &c, 7, "using 5 points, getting them back, using 5 again, and Expire(375). The oldest go first, also when they came back")
}

// Purchase 4 used points of 3, because those of 1 were gone. They come back when 2 is cancelled,
// and nobody has used them since.
func TestCancelDoesNotMoveLaterUses(t *testing.T) {
	history := func(c *Card) {
		buy(t, c, 10, 4, 0, 1)
		buy(t, c, 20, 0, 4, 2)
		buy(t, c, 100, 6, 0, 3)
		buy(t, c, 110, 0, 2, 4)
		cancel(t, c, 2, true)
		wantPoints(t, c, 8, "taking back purchase 2")
	}
	t.Run("expire", func(t *testing.T) {
		var c Card
		history(&c)
		c.Expire(375)
		wantPoints(t, &c, 4, "Expire(375), which ends the 4 points of purchase 1")
	})
	t.Run("cancel", func(t *testing.T) {
		var c Card
		history(&c)
		cancel(t, &c, 1, true)
		wantPoints(t, &c, 4, "taking back purchase 1")
	})
	t.Run("cancel the later one", func(t *testing.T) {
		var c Card
		history(&c)
		cancel(t, &c, 3, false)
		cancel(t, &c, 4, true)
		wantPoints(t, &c, 10, "taking back purchase 4, which used 2 points of purchase 3")
		c.Expire(375)
		wantPoints(t, &c, 6, "Expire(375)")
	})
}

func TestCancelAnExpiredPurchase(t *testing.T) {
	var c Card
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 100, 7, 0, 2)
	c.Expire(375)
	cancel(t, &c, 1, true)
	wantPoints(t, &c, 7, "taking back a purchase whose 5 points have expired")
	cancel(t, &c, 1, false)
}

// Used points were worth something, also when their year is over.
func TestCancelUsedAndExpired(t *testing.T) {
	var c Card
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 100, 1, 3, 2)
	c.Expire(375)
	cancel(t, &c, 1, false)
	wantPoints(t, &c, 1, "a Cancel for purchase 1, which paid for purchase 2, that was refused")
}

func TestCancelWhenAllHasExpired(t *testing.T) {
	var c Card
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 20, 7, 3, 2)
	buy(t, &c, 300, 4, 0, 3)
	c.Expire(400)
	cancel(t, &c, 2, true)
	wantPoints(t, &c, 4, "taking back purchase 2, which used 3 points of purchase 1. Both have expired")
	cancel(t, &c, 1, true)
	wantPoints(t, &c, 4, "taking back purchase 1 as well, whose points are all unused again")
}

func TestCancelRefused(t *testing.T) {
	var c Card
	cancel(t, &c, 1, false)
	buy(t, &c, 10, 5, 0, 1)
	buy(t, &c, 11, 0, 9, 0)
	for _, number := range []int{-1, 0, 2} {
		cancel(t, &c, number, false)
	}
	cancel(t, &c, 1, true)
	cancel(t, &c, 1, false)
	wantPoints(t, &c, 0, "taking back the only purchase twice")
	buy(t, &c, 12, 3, 0, 2)
	wantPoints(t, &c, 3, "a new purchase")
}
