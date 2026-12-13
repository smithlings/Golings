package broadcast

import (
	"bytes"
	"strings"
	"testing"
)

func TestBroadcast(t *testing.T) {
	var audit bytes.Buffer
	var console strings.Builder
	if err := Broadcast("deploy v1.4.2 finished\n", &audit, &console); err != nil {
		t.Fatal(err)
	}
	if audit.String() != console.String() || console.Len() == 0 {
		t.Errorf("audit %q and console %q should both hold the message", audit.String(), console.String())
	}
}
