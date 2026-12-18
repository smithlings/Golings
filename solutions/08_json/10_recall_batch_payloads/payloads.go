// An export job sends the same audit entries to several recipients. Each
// recipient gets a payload holding the shared entries followed by one entry
// of their own, and the payloads are encoded as JSON later, when the
// transport is ready. Build returns one Payload per recipient.
//
// Something learned in an earlier chapter is wrong in this code, so
// recipients receive entries that are not theirs.
//
// Done when: Build, with Entry and Payload, returns one Payload per
// recipient. Each payload's JSON is the shared entries followed by that
// recipient's own entry and nothing else, whatever spare room the shared
// slice has.
package batchpayloads

import "slices"

// Entry is one line of an audit export.
type Entry struct {
	Actor  string `json:"actor"`
	Action string `json:"action"`
}

// Payload is what one recipient receives.
type Payload struct {
	To      string  `json:"to"`
	Entries []Entry `json:"entries"`
}

// Build returns a payload per recipient. own maps a recipient to the entry
// that only they should see, and recipients are served in the order given.
func Build(shared []Entry, recipients []string, own map[string]Entry) []Payload {
	var out []Payload
	for _, to := range recipients {
		out = append(out, Payload{To: to, Entries: append(slices.Clip(shared), own[to])})
	}
	return out
}
