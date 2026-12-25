// Wrong: the sample is right, but every quote in it still needs a backslash

package tags

import "encoding/json"

type Server struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	TLS  bool   `json:"use_tls"`
}

// Sample is the settings file in the manual.
const Sample = "{\"host\": \"localhost\", \"port\": 8443, \"use_tls\": true}"

func Parse(data []byte) (Server, error) {
	var s Server
	err := json.Unmarshal(data, &s)
	return s, err
}
