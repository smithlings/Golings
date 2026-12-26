package feedentries

import (
	"encoding/json"
	"reflect"
	"testing"
)

func decode(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("cannot read %s: %v", data, err)
	}
	return m
}

func TestPartner(t *testing.T) {
	const entry = `{
		"title": "Rain", "text": "It rains.", "tags": ["weather"],
		"photo": {"url": "a.jpg", "size": [640, 480], "by": null},
		"score": 4.5, "place": null, "seen": []
	}`
	out, err := LabelFrom("Coast News", []byte(entry))
	if err != nil {
		t.Fatal(err)
	}
	want := decode(t, []byte(entry))
	want["minutes"], want["partner"] = 1.0, "Coast News"
	if got := decode(t, out); !reflect.DeepEqual(got, want) {
		t.Errorf("LabelFrom returned\n%v\nwant\n%v", got, want)
	}
}

func TestAlmostOurNames(t *testing.T) {
	const entry = `{
		"title": "Rain", "text": "It rains.", "minutes": "3 min",
		"Text": "<p>It rains.</p>", "TAGS": "a,b", "Minutes": {"video": 2}, "id": 12345678901234567890
	}`
	out, err := LabelFrom("Coast News", []byte(entry))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"title": `"Rain"`, "text": `"It rains."`, "minutes": `1`,
		"Text": `"<p>It rains.</p>"`, "TAGS": `"a,b"`, "Minutes": `{"video": 2}`,
	} {
		var a, b any
		if json.Unmarshal(got[name], &a) != nil || json.Unmarshal([]byte(want), &b) != nil || !reflect.DeepEqual(a, b) {
			t.Errorf("%s came out as %s, want %s", name, got[name], want)
		}
	}
	if string(got["id"]) != "12345678901234567890" {
		t.Errorf("id came out as %s, want the same digits", got["id"])
	}
}

func TestOwnEntries(t *testing.T) {
	out, err := Label([]byte(`{"title": "Rain", "text": "It rains.", "tags": ["weather"]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"title": "Rain", "text": "It rains.", "tags": []any{"weather"}, "minutes": 1.0}
	if got := decode(t, out); !reflect.DeepEqual(got, want) {
		t.Errorf("Label returned\n%v\nwant\n%v", got, want)
	}
}
