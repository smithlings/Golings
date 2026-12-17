// I AM NOT DONE

// json.Unmarshal wants the whole input as a []byte. json.NewDecoder reads
// from any io.Reader (a file, an HTTP body) and has options Unmarshal does
// not, such as DisallowUnknownFields, which rejects keys that match no
// field.
//
// Config files need this. Without it a misspelt key is ignored and the
// setting keeps its default without any error.
//
// Done when: Load reads a valid Config from r, and returns an error for a
// key that matches no field, such as a misspelt "timout_seconds".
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
	data, err := io.ReadAll(r)
	if err != nil {
		return c, err
	}
	err = json.Unmarshal(data, &c)
	return c, err
}
