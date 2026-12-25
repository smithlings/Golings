// I AM NOT DONE

// encoding/json works by reflection: it looks at your types while the program runs.
// That way it can only reach exported fields, the ones starting with a capital letter.
// A struct tag sets the key a field uses in the JSON.
//
// Done when: Decode followed by Encode gives back the test's JSON unchanged,
// with the user ID under the key "user_id".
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
