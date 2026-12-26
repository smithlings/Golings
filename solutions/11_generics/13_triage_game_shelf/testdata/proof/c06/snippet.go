package c06

import "encoding/json"

const classicsJSON = `["Chess", "Go", "Ludo"]`

func parse(text string) (names []string, err error) {
	return names, json.Unmarshal([]byte(text), &names)
}

var classics = must(parse(classicsJSON))

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
