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
// TODO:
//  1. Run the exercise: TLS stays false although the input says true.
//  2. Add the tag that maps the "use_tls" key to the TLS field.
package tags

import "encoding/json"

type Server struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	TLS  bool   `json:"use_tls"`
}

func Parse(data []byte) (Server, error) {
	var s Server
	err := json.Unmarshal(data, &s)
	return s, err
}
