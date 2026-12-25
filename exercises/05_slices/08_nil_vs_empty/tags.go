// I AM NOT DONE

// A nil slice and an empty slice both have length 0, both range zero times,
// and you can append to both. Most code should not care which it has.
//
// The difference shows at boundaries. encoding/json writes a nil slice as
// null and an empty slice as []. A JavaScript client doing tags.map(...)
// crashes on null.
//
//	type Page struct{ Items []string }
//	json.Marshal(Page{}) // {"Items":null}: the field is a nil slice
//
// TODO:
//  1. Run the test and see "null" in the JSON.
//  2. Change one line so Tags always encodes as a JSON array.
//
// Done when: Tags("go, cli ,") is [go cli], and Tags of "" or " , ,"
// encodes as [] rather than null.
package tags

import "strings"

// Tags splits a comma-separated tag list, skipping blanks. SplitSeq gives the loop one part
// after the other, and TrimSpace takes the spaces off both ends.
func Tags(raw string) []string {
	var tags []string
	for tag := range strings.SplitSeq(raw, ",") {
		if tag = strings.TrimSpace(tag); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}
