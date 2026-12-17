// I AM NOT DONE

// Many logs and APIs send newline-delimited JSON: one object per line, with
// no array around them. json.Unmarshal rejects that ("invalid character
// after top-level value") because it expects a single value.
//
// A json.Decoder reads one value per Decode call. Call it in a loop until
// it returns io.EOF, which means the input ended cleanly. Any other error
// is a real one.
//
// Done when: CountLevels returns how many entries of each level a stream of
// one-object-per-line JSON holds, and an error for a malformed line.
package logs

import (
	"encoding/json"
	"io"
)

type Entry struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
}

func CountLevels(r io.Reader) (map[string]int, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var e Entry
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, err
	}
	return map[string]int{e.Level: 1}, nil
}
