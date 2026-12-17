// I AM NOT DONE

// Go 1.27 made encoding/json/v2 a standard package. encoding/json (v1) keeps
// its API and now runs on the v2 implementation. New code can import v2:
//
//	import "encoding/json/v2"
//
//	err := json.Unmarshal(data, &v, json.RejectUnknownMembers(true))
//	data, err := json.Marshal(v)
//
// Defaults that changed from v1:
//   - Field names match exactly. v1 matched "Workers" to `json:"workers"`
//     case-insensitively.
//   - A nil slice marshals as [] instead of null, and a nil map as {}.
//   - Duplicate object keys and invalid UTF-8 are errors.
//   - Options are extra arguments to Marshal and Unmarshal. In v1 they were
//     methods on Decoder and Encoder.
//
// TODO:
//  1. Switch the import to encoding/json/v2.
//  2. Reject unknown members with the RejectUnknownMembers option.
package config

import (
	"bytes"
	"encoding/json"
)

type Config struct {
	Addr    string   `json:"addr"`
	Workers int      `json:"workers"`
	Tags    []string `json:"tags"`
}

func Parse(data []byte) (Config, error) {
	var cfg Config
	err := json.NewDecoder(bytes.NewReader(data)).Decode(&cfg)
	return cfg, err
}

func Render(cfg Config) ([]byte, error) {
	return json.Marshal(cfg)
}
