package c06

import (
	"strings"
	"testing"
)

func TestMust(t *testing.T) {
	if len(classics) != 3 {
		t.Errorf("%v", classics)
	}
	defer func() {
		if err, ok := recover().(error); !ok || !strings.Contains(err.Error(), "invalid character") {
			t.Errorf("the panic does not hold the reason: %v", err)
		}
	}()
	must(parse(`["Chess",]`))
}
