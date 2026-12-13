package tags

import (
	"encoding/json"
	"testing"
)

func TestTagsJSON(t *testing.T) {
	cases := map[string]string{
		"go, cli ,": `{"tags":["go","cli"]}`,
		"":          `{"tags":[]}`,
		" , ,":      `{"tags":[]}`,
	}
	for in, want := range cases {
		out, err := json.Marshal(map[string][]string{"tags": Tags(in)})
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != want {
			t.Errorf("Tags(%q) encodes as %s, want %s", in, out, want)
		}
	}
}
