// json.Unmarshal fills the exported fields of a struct from JSON. It needs a
// pointer so it can write into your value. A key matches a field name without
// caring about case, so "host" fills Host. When the names differ, a struct
// tag says which key belongs to the field:
//
//	type Repo struct {
//		FullName string `json:"full_name"`
//	}
//
// A key with no matching field is ignored, and so is a field with no key.
// Neither is an error, so a missing tag goes unnoticed until a value is
// wrong.
//
// The tag stands in backquotes, which make a raw string. In it, quotes and backslashes
// need no backslash, and it can run over several lines. That suits JSON, patterns and Windows
// paths. For a text with \n or a backquote in it, take normal quotes.
//
//	`{"full_name": "ada/notes"}` // the same as "{\"full_name\": \"ada/notes\"}"
//
// Done when:
//
//   - Parse fills every field of the Server it returns from the JSON in the test, TLS included.
//     The key for TLS is "use_tls".
//   - Sample, which the manual shows, is JSON for a server at localhost, port 8443, with
//     TLS. It is written as a raw string, and a test reads your source for that.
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
	"use_tls": true
}`

func Parse(data []byte) (Server, error) {
	var s Server
	err := json.Unmarshal(data, &s)
	return s, err
}
