package schemafromstruct

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

// otherProgram is a program that knows nothing but the schema from Rules, printed as JSON.
func otherProgram(t *testing.T) (check func(data string) error, schema *jsonschema.Schema) {
	t.Helper()
	rules, err := Rules()
	if err != nil {
		t.Fatalf("Rules: %v", err)
	}
	printed, err := json.Marshal(rules)
	if err != nil {
		t.Fatalf("the schema from Rules cannot be printed: %v", err)
	}
	if err := json.Unmarshal(printed, &schema); err != nil {
		t.Fatalf("Rules returned no JSON Schema: %v\n%s", err, printed)
	}
	checker, err := schema.Resolve(nil)
	if err != nil {
		t.Fatalf("nobody can check with the schema from Rules: %v\n%s", err, printed)
	}
	return func(data string) error {
		var value any
		if err := json.Unmarshal([]byte(data), &value); err != nil {
			return err
		}
		return checker.Validate(value)
	}, schema
}

// parseHere is Parse with the rules of this town.
func parseHere(t *testing.T, data string) (Reading, error) {
	t.Helper()
	rules, err := Rules()
	if err != nil {
		t.Fatalf("Rules: %v", err)
	}
	return Parse([]byte(data), rules)
}

func TestGoodReadings(t *testing.T) {
	check, _ := otherProgram(t)
	long := strings.Repeat("ü", 200)
	for _, tt := range []struct {
		data string
		want Reading
	}{
		{`{"meter": "W-104233", "kind": "cold", "value": 381}`, Reading{"W-104233", "cold", 381, ""}},
		{`{"meter": "W-000000", "kind": "hot", "value": 0, "note": "new meter"}`, Reading{"W-000000", "hot", 0, "new meter"}},
		{`{"meter": "W-999999", "kind": "hot", "value": 999999, "note": ""}`, Reading{"W-999999", "hot", 999999, ""}},
		{fmt.Sprintf(`{"meter": "W-104233", "kind": "cold", "value": 1, "note": %q}`, long), Reading{"W-104233", "cold", 1, long}},
	} {
		got, err := parseHere(t, tt.data)
		if err != nil {
			t.Errorf("Parse(%s): %v, want no error", tt.data, err)
		} else if got != tt.want {
			t.Errorf("Parse(%s) = %+v, want %+v", tt.data, got, tt.want)
		}
		if err := check(tt.data); err != nil {
			t.Errorf("a program with the schema refuses %s: %v", tt.data, err)
		}
	}
}

func TestBadReadings(t *testing.T) {
	check, _ := otherProgram(t)
	for _, tt := range []struct{ name, data, key string }{
		{"no meter", `{"kind": "cold", "value": 381}`, "meter"},
		{"no kind", `{"meter": "W-104233", "value": 381}`, "kind"},
		{"no value", `{"meter": "W-104233", "kind": "cold"}`, "value"},
		{"a meter with another form", `{"meter": "kitchen", "kind": "cold", "value": 381}`, "meter"},
		{"seven digits", `{"meter": "W-1042331", "kind": "cold", "value": 381}`, "meter"},
		{"text before the meter", `{"meter": "NEW-104233", "kind": "cold", "value": 381}`, "meter"},
		{"a second line in the meter", `{"meter": "W-104233\nkitchen", "kind": "cold", "value": 381}`, "meter"},
		{"a line break after the meter", `{"meter": "W-104233\n", "kind": "cold", "value": 381}`, "meter"},
		{"an empty meter", `{"meter": "", "kind": "cold", "value": 381}`, "meter"},
		{"a kind that does not exist", `{"meter": "W-104233", "kind": "warm", "value": 381}`, "kind"},
		{"less than 0", `{"meter": "W-104233", "kind": "cold", "value": -1}`, "value"},
		{"more than 999999", `{"meter": "W-104233", "kind": "cold", "value": 1000000}`, "value"},
		{"a value with a fraction", `{"meter": "W-104233", "kind": "cold", "value": 381.5}`, "value"},
		{"a value in quotes", `{"meter": "W-104233", "kind": "cold", "value": "381"}`, "value"},
		{"null as the value", `{"meter": "W-104233", "kind": "cold", "value": null}`, "value"},
		{"null as the note", `{"meter": "W-104233", "kind": "cold", "value": 381, "note": null}`, "note"},
		{"201 characters", `{"meter": "W-104233", "kind": "cold", "value": 381, "note": "` + strings.Repeat("a", 201) + `"}`, "note"},
		{"a key that nobody knows", `{"meter": "W-104233", "kind": "cold", "value": 381, "paid": true}`, "paid"},
		{"a key in capitals", `{"METER": "W-104233", "kind": "cold", "value": 381}`, "METER"},
		{"a list", `[{"meter": "W-104233", "kind": "cold", "value": 381}]`, ""},
		{"null", `null`, ""},
		{"text after the JSON", `{"meter": "W-104233", "kind": "cold", "value": 381} thanks`, ""},
		{"two readings", `{"meter": "W-104233", "kind": "cold", "value": 381} {"meter": "W-104234", "kind": "hot", "value": 12}`, ""},
		{"half of the JSON", `{"meter": "W-104233", "kind": "co`, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseHere(t, tt.data)
			if err == nil {
				t.Errorf("Parse(%s) = %+v and no error, want an error", tt.data, got)
			} else if !strings.Contains(err.Error(), tt.key) {
				t.Errorf("Parse(%s): error %q does not name the key %q", tt.data, err, tt.key)
			}
			if check(tt.data) == nil {
				t.Errorf("a program with the schema accepts %s, want it refused as in Parse", tt.data)
			}
		})
	}
}

func TestDescriptions(t *testing.T) {
	_, schema := otherProgram(t)
	for _, key := range []string{"meter", "kind", "value", "note"} {
		if p := schema.Properties[key]; p == nil {
			t.Errorf("the schema says nothing about %q", key)
		} else if strings.TrimSpace(p.Description) == "" {
			t.Errorf("the schema has no description for %q", key)
		}
	}
}

// The next town has rules of its own. A rule that also stands in Parse shows up here.
func TestRulesOfTheNextTown(t *testing.T) {
	rules := &jsonschema.Schema{
		Type:     "object",
		Required: []string{"meter", "value"},
		Properties: map[string]*jsonschema.Schema{
			"meter": {Type: "string", Pattern: `^[WG]-[0-9]{6,7}$`},
			"kind":  {Type: "string", Enum: []any{"cold", "gas"}},
			"value": {Type: "integer", Minimum: new(-10.0), Maximum: new(5000000.0)},
			"note":  {Type: "string", MaxLength: new(300)},
		},
		AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}}, // no other keys
	}
	long := strings.Repeat("a", 300)
	for _, tt := range []struct {
		data string
		want Reading
	}{
		{`{"meter": "G-1042331", "kind": "cold", "value": 1}`, Reading{"G-1042331", "cold", 1, ""}},
		{`{"meter": "W-104233", "kind": "gas", "value": 1}`, Reading{"W-104233", "gas", 1, ""}},
		{`{"meter": "W-104233", "value": 1}`, Reading{"W-104233", "", 1, ""}},
		{`{"meter": "W-104233", "kind": "cold", "value": 5000000}`, Reading{"W-104233", "cold", 5000000, ""}},
		{`{"meter": "W-104233", "kind": "cold", "value": -10}`, Reading{"W-104233", "cold", -10, ""}},
		{fmt.Sprintf(`{"meter": "W-104233", "kind": "cold", "value": 1, "note": %q}`, long), Reading{"W-104233", "cold", 1, long}},
	} {
		if got, err := Parse([]byte(tt.data), rules); err != nil {
			t.Errorf("the rules of the next town allow %s, and Parse with these rules says: %v", tt.data, err)
		} else if got != tt.want {
			t.Errorf("Parse(%s) = %+v, want %+v", tt.data, got, tt.want)
		}
	}
	const hot = `{"meter": "W-104233", "kind": "hot", "value": 1}`
	if got, err := Parse([]byte(hot), rules); err == nil {
		t.Errorf("the rules of the next town do not allow the kind hot, and Parse with these rules returned %+v and no error", got)
	}
}

func TestPatternForOtherLanguages(t *testing.T) {
	_, schema := otherProgram(t)
	if p := schema.Properties["meter"]; p == nil {
		t.Error("the schema says nothing about \"meter\"")
	} else {
		for _, onlyGo := range []string{`\A`, `\z`, `[[:`} {
			if strings.Contains(p.Pattern, onlyGo) {
				t.Errorf("the pattern is %s, and JavaScript does not know the %s in it", p.Pattern, onlyGo)
			}
		}
	}
}
