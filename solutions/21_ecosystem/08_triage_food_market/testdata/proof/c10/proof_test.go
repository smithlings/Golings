package c10

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

type Order struct {
	Article string
	Paid    bool
}

type shop struct{}

func (shop) Place(article string) (Order, error) {
	if os.Getenv("MARKET_SHOP") == "down" {
		return Order{}, errors.New("the stall is closed")
	}
	return Order{Article: article}, nil
}

func startShop(*testing.T) shop { return shop{} }

func TestAnErrorHangsTheTest(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestPlaceOrder$", "-test.timeout=1s")
	cmd.Env = append(os.Environ(), "MARKET_SHOP=down")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "test timed out after 1s") {
		t.Errorf("the test ends with %v, want it to run until its time is up:\n%s", err, out)
	}
}
