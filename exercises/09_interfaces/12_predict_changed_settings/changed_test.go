package changedsettings

import (
	"encoding/json"
	"slices"
	"testing"
)

func settings(t *testing.T, data string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestChanged(t *testing.T) {
	for _, tt := range []struct {
		before, after string
		want          []string
	}{
		{`{"port": 8080, "debug": true}`, `{"port": 8080, "debug": true}`, nil},
		{`{"port": 8080, "debug": true, "name": "shop"}`, `{"port": 9090, "debug": false, "name": "shop"}`, []string{"debug", "port"}},
		{`{"port": 8080}`, `{"port": "8080"}`, []string{"port"}},
		{`{"old": 1}`, `{"new": 1}`, []string{"new", "old"}},
		{`{}`, `{"proxy": null}`, []string{"proxy"}},
		{`{"proxy": null}`, `{}`, []string{"proxy"}},
		{`{"proxy": null}`, `{"proxy": null}`, nil},
		{`{"proxy": null}`, `{"proxy": ""}`, []string{"proxy"}},
		{`{"hosts": "a.example.com"}`, `{"hosts": ["a.example.com"]}`, []string{"hosts"}},
		{`{"hosts": ["a.example.com"]}`, `{"hosts": ["a.example.com"]}`, nil},
		{`{"hosts": ["a", "b"]}`, `{"hosts": ["a", "c"]}`, []string{"hosts"}},
		{`{"hosts": ["a", "b"]}`, `{"hosts": ["b", "a"]}`, []string{"hosts"}},
		{`{"hosts": ["a", "b"]}`, `{"hosts": ["a b"]}`, []string{"hosts"}},
		{`{"hosts": ["a", "b"]}`, `{"hosts": ["a"]}`, []string{"hosts"}},
		{`{"ports": [1, 2]}`, `{"ports": ["1", "2"]}`, []string{"ports"}},
		{`{"mail": {"from": "x", "tries": [1, 5]}}`, `{"mail": {"tries": [1, 5], "from": "x"}}`, nil},
		{`{"mail": {"from": "x", "tries": [1, 5]}}`, `{"mail": {"from": "x", "tries": [1, 6]}}`, []string{"mail"}},
		{`{"mail": {"cc": null}}`, `{"mail": {"bcc": null}}`, []string{"mail"}},
		{`{"mail": {"cc": null}}`, `{"mail": {}}`, []string{"mail"}},
		{`{"rows": [[1, 2]]}`, `{"rows": [["1", "2"]]}`, []string{"rows"}},
		{`{"rows": [[1, 2], []]}`, `{"rows": [[1, 2], []]}`, nil},
	} {
		// Each pair is its own test, so that one that stops the program names itself.
		t.Run(tt.before+" to "+tt.after, func(t *testing.T) {
			got := Changed(settings(t, tt.before), settings(t, tt.after))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Changed = %q, want %q", got, tt.want)
			}
		})
	}
}
