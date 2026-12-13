// I AM NOT DONE

// encoding/json works by reflection, and reflection can only reach exported
// fields, the ones starting with a capital letter. A lowercase field is
// skipped when encoding and when decoding, and nothing reports it. A tag
// on a lowercase field changes nothing.
//
//	type Account struct {
//		Name    string `json:"name"` // encoded and decoded
//		balance int                  // invisible to encoding/json
//	}
//
// TODO:
//  1. Run the exercise: the session loses its user ID on the round trip.
//  2. Fix the struct so the user ID is encoded and decoded under the key
//     "user_id".
package session

import "encoding/json"

type Session struct {
	ID     string `json:"id"`
	userID int    `json:"user_id"`
}

func Decode(data []byte) (Session, error) {
	var s Session
	err := json.Unmarshal(data, &s)
	return s, err
}

func Encode(s Session) ([]byte, error) {
	return json.Marshal(s)
}
