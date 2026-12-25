package c01

import (
	"net"
	"net/http"
	"testing"

	parcels "github.com/smithlings/golings/solutions/27_beyond_rest/01_first_call"
)

func TestTheShopsGetNoAnswer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go Serve(l, &parcels.Desk{Parcels: map[string]parcels.Place{"B-204": {City: "Porto", DaysLeft: 2}}})
	t.Cleanup(func() { l.Close() })
	resp, err := http.Get("http://" + l.Addr().String() + "/parcels/B-204")
	if err == nil {
		resp.Body.Close()
		t.Errorf("a shop got the answer %s, want an error", resp.Status)
	}
}
