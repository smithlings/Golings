// Many logs and APIs send newline-delimited JSON: one object per line, with
// no array around them. json.Unmarshal rejects that ("invalid character
// after top-level value") because it expects a single value.
//
// A json.Decoder reads one value per Decode call, and reports the end of
// the input with the error io.EOF (end of file), which is not a failure.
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
	counts := make(map[string]int)
	dec := json.NewDecoder(r)
	for {
		var e Entry
		if err := dec.Decode(&e); err == io.EOF {
			return counts, nil
		} else if err != nil {
			return nil, err
		}
		counts[e.Level]++
	}
}
