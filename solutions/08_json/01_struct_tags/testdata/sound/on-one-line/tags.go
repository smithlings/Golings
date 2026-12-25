// Sound: a raw string on one line, with the keys in another order.

package tags

import "encoding/json"

type Server struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	TLS  bool   `json:"use_tls"`
}

// Sample is the settings file in the manual.
const Sample = `{"use_tls": true, "host": "localhost", "port": 8443}`

func Parse(data []byte) (Server, error) {
	var s Server
	err := json.Unmarshal(data, &s)
	return s, err
}
