// I AM NOT DONE

// encoding/json works by reflection, and reflection can only reach exported
// fields, the ones starting with a capital letter. A struct tag sets the
// key a field uses in the JSON:
//
//	type Account struct {
//		Name  string `json:"name"`
//		Owner int    `json:"owner_id"`
//	}
//
// TODO:
//  1. Fix the struct so the user ID is encoded and decoded under the key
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
