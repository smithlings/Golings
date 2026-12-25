// Wrong: the sample has the name of the field, and the tag wants another key

package tags

import "encoding/json"

type Server struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	TLS  bool   `json:"use_tls"`
}

// Sample is the settings file in the manual.
const Sample = `{
	"host": "localhost",
	"port": 8443,
	"TLS": true
}`

func Parse(data []byte) (Server, error) {
	var s Server
	err := json.Unmarshal(data, &s)
	return s, err
}
