// Many logs and APIs send newline-delimited JSON: one object per line, with
// no array around them. json.Unmarshal rejects that ("invalid character
// after top-level value") because it expects a single value.
//
// A json.Decoder reads one value per Decode call. Call it in a loop until
// it returns io.EOF, which means the input ended cleanly:
//
//	for {
//		var m Metric
//		if err := dec.Decode(&m); err == io.EOF {
//			break
//		} else if err != nil {
//			return err
//		}
//		// use m
//	}
//
// TODO:
//  1. Rewrite CountLevels to decode one Entry at a time with a json.Decoder.
//  2. Count entries per level. Return any error other than io.EOF.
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
