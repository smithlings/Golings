// json.Unmarshal wants the whole input as a []byte. json.NewDecoder reads
// from any io.Reader (a file, an HTTP body) and has options Unmarshal does
// not, such as rejecting keys that match no field:
//
//	dec := json.NewDecoder(r)
//	dec.DisallowUnknownFields()
//	err := dec.Decode(&v)
//
// Config files need this. Without it a misspelt key is ignored and the
// setting keeps its default without any error.
//
// TODO:
//  1. Replace io.ReadAll + json.Unmarshal in Load with a json.Decoder.
//  2. Make it reject unknown fields, so the misspelt key in the test fails.
package config

import (
	"encoding/json"
	"io"
)

type Config struct {
	Addr           string `json:"addr"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

func Load(r io.Reader) (Config, error) {
	var c Config
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	err := dec.Decode(&c)
	return c, err
}
