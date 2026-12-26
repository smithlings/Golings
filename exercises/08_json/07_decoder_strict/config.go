// I AM NOT DONE

// json.Unmarshal wants the whole input as a []byte. A json.Decoder reads
// from any io.Reader (a file, an HTTP body) and has settings Unmarshal does
// not. After dec.DisallowUnknownFields(), a key that matches no field is an error.
//
// Config files need this. Without it a misspelt key is ignored and the
// setting keeps its default without any error.
//
// Decode reads one value and leaves what follows it unread, without an error.
//
// Done when: Load reads a valid Config from r, and returns an error for a
// key that matches no field, such as a misspelt "timout_seconds", and for
// anything but white space after the object, as it does now.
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
