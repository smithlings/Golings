package session

import "testing"

func TestRoundTrip(t *testing.T) {
	in := `{"id":"s-81","user_id":42}`
	s, err := Decode([]byte(in))
	if err != nil {
		t.Fatalf("Decode returned %v", err)
	}
	out, err := Encode(s)
	if err != nil {
		t.Fatalf("Encode returned %v", err)
	}
	if string(out) != in {
		t.Errorf("round trip changed the data:\n got %s\nwant %s\na field encoding/json cannot see is dropped without an error", out, in)
	}
}
